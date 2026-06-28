package jobs


import (
	"context"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/spf13/cobra"
)

func WGListenerCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	lport, _ := cmd.Flags().GetUint32("lport")
	nport, _ := cmd.Flags().GetUint32("nport")
	keyExchangePort, _ := cmd.Flags().GetUint32("key-port")

	con.PrintInfof("Starting Wireguard listener (udp:%d, tcp-comms:%d, key-exchange:%d) ...\n", lport, nport, keyExchangePort)
	wg, err := con.Rpc.StartWGListener(context.Background(), &clientpb.WGListenerReq{
		Port:    lport,
		NPort:   nport,
		KeyPort: keyExchangePort,
	})
	con.Println()
	if err != nil {
		con.PrintErrorf("%s\n", err)
	} else {
		con.PrintInfof("Successfully started job #%d\n", wg.JobID)
	}
}
