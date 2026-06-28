package beacons


import (
	"github.com/spf13/cobra"

	"github.com/cryptdefender3232/phantom/client/console"
)

func BeaconsRmCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	beacon, err := SelectBeacon(con)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	grpcCtx, cancel := con.GrpcContext(cmd)
	defer cancel()
	_, err = con.Rpc.RmBeacon(grpcCtx, beacon)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	con.PrintInfof("Beacon removed (%s)\n", beacon.ID)
}
