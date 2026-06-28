package hosts


import (
	"context"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/spf13/cobra"
)

func HostsRmCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	host, err := SelectHost(con)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	_, err = con.Rpc.HostRm(context.Background(), host)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	con.PrintInfof("Removed host from database\n")
}
