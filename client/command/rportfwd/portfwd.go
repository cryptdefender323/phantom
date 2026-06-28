package rportfwd


import (
	"context"
	"fmt"
	"strconv"

	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/rsteube/carapace"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func RportFwdListenersCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session := con.ActiveTarget.GetSessionInteractive()
	if session == nil {
		return
	}

	rportfwdListeners, err := con.Rpc.GetRportFwdListeners(context.Background(), &phantompb.RportFwdListenersReq{
		Request: con.ActiveTarget.Request(cmd),
	})
	if err != nil {
		con.PrintWarnf("%s\n", err)
		return
	}
	PrintRportFwdListeners(rportfwdListeners, cmd.Flags(), con)
}

func PrintRportFwdListeners(rportfwdListeners *phantompb.RportFwdListeners, flags *pflag.FlagSet, con *console.PhantomClient) {
	if rportfwdListeners.Response != nil && rportfwdListeners.Response.Err != "" {
		con.PrintErrorf("%s\n", rportfwdListeners.Response.Err)
		return
	}

	if len(rportfwdListeners.Listeners) == 0 {
		con.PrintInfof("No reverse port forwards\n")
		return
	}

	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	tw.AppendHeader(table.Row{
		"ID",
		"Remote Address",
		"Bind Address",
	})
	for _, p := range rportfwdListeners.Listeners {
		tw.AppendRow(table.Row{
			p.ID,
			p.ForwardAddress,
			p.BindAddress,
		})
	}
	con.Printf("%s\n", tw.Render())
}

func PortfwdIDCompleter(con *console.PhantomClient) carapace.Action {
	callback := func(_ carapace.Context) carapace.Action {
		results := make([]string, 0)

		rportfwdListeners, err := con.Rpc.GetRportFwdListeners(context.Background(), &phantompb.RportFwdListenersReq{
			Request: con.ActiveTarget.Request(con.App.ActiveMenu().Root()),
		})
		if err != nil {
			return carapace.ActionMessage("failed to get remote port forwarders: %s", err.Error())
		}

		for _, fwd := range rportfwdListeners.Listeners {
			results = append(results, strconv.Itoa(int(fwd.ID)))
			faddr := fmt.Sprintf("%s:%d", fwd.ForwardAddress, fwd.ForwardPort)
			laddr := fmt.Sprintf("%s:%d", fwd.BindAddress, fwd.BindPort)
			results = append(results, fmt.Sprintf("%s <- %s", laddr, faddr))
		}

		if len(results) == 0 {
			return carapace.ActionMessage("no remote port forwarders")
		}

		return carapace.ActionValuesDescribed(results...).Tag("remote port forwarders")
	}

	return carapace.ActionCallback(callback)
}
