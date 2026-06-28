package pivots


import (
	"context"
	"fmt"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/spf13/cobra"
)

func StartTCPListenerCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session := con.ActiveTarget.GetSessionInteractive()
	if session == nil {
		return
	}
	bind, _ := cmd.Flags().GetString("bind")
	lport, _ := cmd.Flags().GetUint16("lport")
	listener, err := con.Rpc.PivotStartListener(context.Background(), &phantompb.PivotStartListenerReq{
		Type:        phantompb.PivotType_TCP,
		BindAddress: fmt.Sprintf("%s:%d", bind, lport),
		Request:     con.ActiveTarget.Request(cmd),
	})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	if listener.Response != nil && listener.Response.Err != "" {
		con.PrintErrorf("%s\n", listener.Response.Err)
		return
	}
	con.PrintInfof("Started tcp pivot listener %s with id %d\n", listener.BindAddress, listener.ID)
}

func StartNamedPipeListenerCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session := con.ActiveTarget.GetSessionInteractive()
	if session == nil {
		return
	}
	allowAll, _ := cmd.Flags().GetBool("allow-all")
	bind, _ := cmd.Flags().GetString("bind")

	var options []bool
	options = append(options, allowAll)
	listener, err := con.Rpc.PivotStartListener(context.Background(), &phantompb.PivotStartListenerReq{
		Type:        phantompb.PivotType_NamedPipe,
		BindAddress: bind,
		Request:     con.ActiveTarget.Request(cmd),
		Options:     options,
	})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	if listener.Response != nil && listener.Response.Err != "" {
		con.PrintErrorf("%s\n", listener.Response.Err)
		return
	}
	con.PrintInfof("Started named pipe pivot listener %s with id %d\n", listener.BindAddress, listener.ID)
}
