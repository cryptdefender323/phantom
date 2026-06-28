package portfwd


import (
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/core"
	"github.com/spf13/cobra"
)

func PortfwdRmCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	portfwdID, _ := cmd.Flags().GetInt("id")
	if portfwdID < 1 {
		con.PrintErrorf("Must specify a valid portfwd id\n")
		return
	}
	found := core.Portfwds.Remove(portfwdID)
	if !found {
		con.PrintErrorf("No portfwd with id %d\n", portfwdID)
	} else {
		con.PrintInfof("Removed portfwd\n")
	}
}
