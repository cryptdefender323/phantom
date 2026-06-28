package filesystem


import (
	"context"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/proto"
)

func MvCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) (err error) {
	session, beacon := con.ActiveTarget.GetInteractive()
	if session == nil && beacon == nil {
		return
	}

	src := args[0]

	dst := args[1]

	mv, err := con.Rpc.Mv(context.Background(), &phantompb.MvReq{
		Request: con.ActiveTarget.Request(cmd),
		Src:     src,
		Dst:     dst,
	})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}

	mv.Src, mv.Dst = src, dst

	if mv.Response != nil && mv.Response.Async {
		con.AddBeaconCallback(mv.Response.TaskID, func(task *clientpb.BeaconTask) {
			err = proto.Unmarshal(task.Response, mv)
			if err != nil {
				con.PrintErrorf("Failed to decode response %s\n", err)
				return
			}
		})
		con.PrintAsyncResponse(mv.Response)
	} else {
		PrintMv(mv, con)
	}
	return
}

func PrintMv(mv *phantompb.Mv, con *console.PhantomClient) {
	if mv.Response != nil && mv.Response.Err != "" {
		con.PrintErrorf("%s\n", mv.Response.Err)
		return
	}
	con.PrintInfof("%s > %s\n", mv.Src, mv.Dst)
}
