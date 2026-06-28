package portfwd


import (
	"fmt"
	"sort"
	"strconv"

	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/core"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/rsteube/carapace"
	"github.com/spf13/cobra"
)

func PortfwdCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	PrintPortfwd(con)
}

func PrintPortfwd(con *console.PhantomClient) {
	portfwds := core.Portfwds.List()
	if len(portfwds) == 0 {
		con.PrintInfof("No port forwards\n")
		return
	}
	sort.Slice(portfwds, func(i, j int) bool {
		return portfwds[i].ID < portfwds[j].ID
	})

	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	tw.AppendHeader(table.Row{
		"ID",
		"Session ID",
		"Bind Address",
		"Remote Address",
	})
	for _, p := range portfwds {
		tw.AppendRow(table.Row{
			p.ID,
			p.SessionID,
			p.BindAddr,
			p.RemoteAddr,
		})
	}
	con.Printf("%s\n", tw.Render())
}

func PortfwdIDCompleter(_ *console.PhantomClient) carapace.Action {
	callback := func(_ carapace.Context) carapace.Action {
		results := make([]string, 0)

		portfwds := core.Portfwds.List()
		if len(portfwds) == 0 {
			return carapace.ActionMessage("no active local port forwarders")
		}

		for _, fwd := range portfwds {
			results = append(results, strconv.Itoa(int(fwd.ID)))
			results = append(results, fmt.Sprintf("%s (%s)", fwd.BindAddr, fwd.SessionID))
		}

		if len(results) == 0 {
			return carapace.ActionMessage("no local port forwarders")
		}

		return carapace.ActionValuesDescribed(results...).Tag("local port forwarders")
	}

	return carapace.ActionCallback(callback)
}
