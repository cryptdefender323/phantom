package hosts


import (
	"bytes"
	"fmt"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/forms"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
)

func HostsIOCCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	host, err := SelectHost(con)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	if 0 < len(host.IOCs) {
		con.Printf("%s\n", hostIOCsTable(host, con))
	} else {
		con.Println()
		con.PrintInfof("No IOCs tracked on host\n")
	}
}

func hostIOCsTable(host *clientpb.Host, con *console.PhantomClient) string {
	tw := table.NewWriter()
	tw.SetStyle(table.StyleBold)
	tw.AppendHeader(table.Row{"File Path", "SHA-256"})
	for _, ioc := range host.IOCs {
		tw.AppendRow(table.Row{
			ioc.Path,
			ioc.FileHash,
		})
	}
	return tw.Render()
}

func SelectHostIOC(host *clientpb.Host, con *console.PhantomClient) (*clientpb.IOC, error) {
	var keys []string
	iocMap := make(map[string]*clientpb.IOC)
	for _, ioc := range host.IOCs {
		keys = append(keys, ioc.ID)
		iocMap[ioc.ID] = ioc
	}
	sort.Strings(keys)

	outputBuf := bytes.NewBufferString("")
	table := tabwriter.NewWriter(outputBuf, 0, 2, 2, ' ', 0)

	for _, key := range keys {
		ioc := iocMap[key]
		fmt.Fprintf(table, "%s\t%s\t\n",
			ioc.Path,
			ioc.FileHash,
		)
	}
	table.Flush()

	options := strings.Split(outputBuf.String(), "\n")
	options = options[:len(options)-1]
	selected := ""
	_ = forms.Select("Select an IOC:", options, &selected)
	if selected == "" {
		return nil, ErrNoSelection
	}

	for index, option := range options {
		if option == selected {
			return iocMap[keys[index]], nil
		}
	}
	return nil, ErrNoSelection
}
