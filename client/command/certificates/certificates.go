package certificates

import (
	"context"
	"time"

	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)


const (
	timeFormat = "2006-01-02 15:04:05 UTC-0700"
)

const (
	MTLSTransport uint32 = 1 << iota
	HTTPSTransport
	AllTransports
)

const (
	ServerRole uint32 = 8 << iota
	ImplantRole
	AllRoles
)

func CertificateInfoCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	var chosenOptions uint32

	if cmd.Flags().Changed("mtls") {
		if cmd.Flags().Changed("https") {
			chosenOptions = AllTransports
		} else {
			chosenOptions = MTLSTransport
		}
	} else if cmd.Flags().Changed("https") {
		chosenOptions = HTTPSTransport
	} else {
		chosenOptions = AllTransports
	}

	if cmd.Flags().Changed("server") {
		if cmd.Flags().Changed("implant") {
			chosenOptions |= AllRoles
		} else {
			chosenOptions |= ServerRole
		}
	} else if cmd.Flags().Changed("implant") {
		chosenOptions |= ImplantRole
	} else {
		chosenOptions |= AllRoles
	}

	request := &clientpb.CertificatesReq{
		CategoryFilters: chosenOptions,
	}

	request.CN, _ = cmd.Flags().GetString("cn")

	certificateInfo, err := con.Rpc.GetCertificateInfo(context.Background(), request)
	if err != nil {
		con.PrintErrorf("could not get certificate information from database: %s", err.Error())
		return
	}

	printCertificateInfo(con, certificateInfo.Info)
}

func checkCertExpiry(expiryTime time.Time) console.TextStyle {
	if expiryTime.Before(time.Now()) || expiryTime.Equal(time.Now()) {
		return console.StyleBoldRed
	}

	if expiryTime.Before(time.Now().Add(168 * time.Hour)) {
		return console.StyleBoldRed
	}

	if expiryTime.Before(time.Now().Add(730 * time.Hour)) {
		return console.StyleBoldOrange
	}

	return console.StyleNormal
}

func printCertificateInfo(con *console.PhantomClient, certData []*clientpb.CertificateData) {
	width, _, err := term.GetSize(0)
	if err != nil {
		width = 999
	}

	if len(certData) == 0 {
		con.PrintWarnf("There are no certificates in the database matching the given parameters.\n")
		return
	}

	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	wideTermWidth := con.Settings.SmallTermWidth < width

	if wideTermWidth {
		tw.AppendHeader(table.Row{
			"ID",
			"Common Name",
			"Creation Time",
			"Certificate Type",
			"Key Algorithm",
			"Validity Start",
			"Expires",
		})
	} else {
		tw.AppendHeader(table.Row{
			"ID",
			"Common Name",
			"Expires",
		})
	}

	for _, cert := range certData {
		rowStyle := console.StyleNormal

		expiry, err := time.Parse(timeFormat, cert.ValidityExpiry)
		if err == nil {
			rowStyle = checkCertExpiry(expiry)
		}
		if wideTermWidth {
			tw.AppendRow(table.Row{
				rowStyle.Render(cert.ID),
				rowStyle.Render(cert.CN),
				rowStyle.Render(cert.CreationTime),
				rowStyle.Render(cert.Type),
				rowStyle.Render(cert.KeyAlgorithm),
				rowStyle.Render(cert.ValidityStart),
				rowStyle.Render(cert.ValidityExpiry),
			})
		} else {
			tw.AppendRow(table.Row{
				rowStyle.Render(cert.ID),
				rowStyle.Render(cert.CN),
				rowStyle.Render(cert.ValidityExpiry),
			})
		}

	}

	tw.SortBy([]table.SortBy{{Name: "Expires", Mode: table.Dsc}})

	con.Printf("%s\n", tw.Render())
}
