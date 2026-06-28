package socks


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

func SocksCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	socks := core.SocksProxies.List()
	if len(socks) == 0 {
		con.PrintInfof("No socks5 proxies\n")
		return
	}
	sort.Slice(socks, func(i, j int) bool {
		return socks[i].ID < socks[j].ID
	})

	session := con.ActiveTarget.GetSession()

	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	tw.AppendHeader(table.Row{
		"ID",
		"Session ID",
		"Bind Address",
		"Username",
		"Passwords",
	})
	for _, p := range socks {
		if session != nil && session.ID != p.SessionID {
			continue
		}
		tw.AppendRow(table.Row{p.ID, p.SessionID, p.BindAddr, p.Username, p.Password})
	}

	con.Printf("%s\n", tw.Render())
}

func SocksIDCompleter(_ *console.PhantomClient) carapace.Action {
	callback := func(_ carapace.Context) carapace.Action {
		results := make([]string, 0)

		socks := core.SocksProxies.List()
		if len(socks) == 0 {
			return carapace.ActionMessage("no active Socks proxies")
		}

		for _, serv := range socks {
			results = append(results, strconv.Itoa(int(serv.ID)))
			results = append(results, fmt.Sprintf("%s [%s] (%s)", serv.BindAddr, serv.Username, serv.SessionID))
		}

		if len(results) == 0 {
			return carapace.ActionMessage("no Socks servers")
		}

		return carapace.ActionValuesDescribed(results...).Tag("socks servers")
	}

	return carapace.ActionCallback(callback)
}
