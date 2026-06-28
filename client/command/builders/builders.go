package builders


import (
	"context"
	"fmt"
	"strings"

	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
)

func BuildersCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	builders, err := con.Rpc.Builders(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("%s", err)
		return
	}
	if len(builders.Builders) == 0 {
		con.PrintInfof("No external builders connected to server\n")
	} else {
		PrintBuilders(builders.Builders, con)
	}
}

func PrintBuilders(externalBuilders []*clientpb.Builder, con *console.PhantomClient) {
	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	tw.AppendHeader(table.Row{
		"Name", "Operator", "Templates", "Platform", "Compiler Targets",
	})
	for _, builder := range externalBuilders {

		targets := []string{}
		for _, target := range builder.Targets {
			targets = append(targets, fmt.Sprintf("%s:%s/%s", target.Format, target.GOOS, target.GOARCH))
		}

		row := table.Row{
			builder.Name,
			builder.OperatorName,
			strings.Join(builder.Templates, ", "),
			fmt.Sprintf("%s/%s", builder.GOOS, builder.GOARCH),
			strings.Join(targets, "\n"),
		}
		tw.AppendRow(table.Row(row))
	}
	con.Printf("%s\n", tw.Render())
}
