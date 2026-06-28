package socks


import (
	"context"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/core"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/spf13/cobra"
)

func SocksStopCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	socksID, _ := cmd.Flags().GetUint64("id")
	if socksID < 1 {
		con.PrintErrorf("Must specify a valid socks5 id\n")
		return
	}
	found := core.SocksProxies.Remove(socksID)
	if !found {
		con.PrintErrorf("No socks5 with id %d\n", socksID)
	} else {
		con.PrintInfof("Removed socks5\n")
	}

	con.Rpc.CloseSocks(context.Background(), &phantompb.Socks{})
}
