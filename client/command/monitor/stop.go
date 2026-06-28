package monitor


import (
	"context"

	"github.com/spf13/cobra"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
)

func MonitorStopCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	_, err := con.Rpc.MonitorStop(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	con.PrintInfof("Stopped monitoring threat intel platforms for implants hashes\n")
}
