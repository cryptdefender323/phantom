package operators


import (
	"context"

	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
)

func OperatorsCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	operators, err := con.Rpc.GetOperators(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("%s\n", err)
	} else if 0 < len(operators.Operators) {
		displayOperators(operators.Operators, con)
	} else {
		con.PrintInfof("No remote operators connected\n")
	}
}

func displayOperators(operators []*clientpb.Operator, con *console.PhantomClient) {
	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	tw.AppendHeader(table.Row{
		"Name",
		"Status",
	})
	for _, operator := range operators {
		tw.AppendRow(table.Row{
			console.StyleBold.Render(operator.Name),
			status(operator.Online),
		})
	}
	con.Printf("%s\n", tw.Render())
}

func status(isOnline bool) string {
	if isOnline {
		return console.StyleBoldGreen.Render("Online")
	}
	return console.StyleBoldRed.Render("Offline")
}
