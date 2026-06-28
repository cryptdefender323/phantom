package wireguard


import (
	"context"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/spf13/cobra"
)

func WGSocksStartCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session := con.ActiveTarget.GetSessionInteractive()
	if session == nil {
		return
	}
	if session.Transport != "wg" {
		con.PrintErrorf("This command is only supported for Wireguard implants")
		return
	}

	bindPort, _ := cmd.Flags().GetInt32("bind")

	socks, err := con.Rpc.WGStartSocks(context.Background(), &phantompb.WGSocksStartReq{
		Port:    int32(bindPort),
		Request: con.ActiveTarget.Request(cmd),
	})
	if err != nil {
		con.PrintErrorf("Error: %v", err)
		return
	}

	if socks.Response != nil && socks.Response.Err != "" {
		con.PrintErrorf("Error: %s\n", err)
		return
	}

	if socks.Server != nil {
		con.PrintInfof("Started SOCKS server on %s\n", socks.Server.LocalAddr)
	}
}
