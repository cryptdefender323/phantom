package filesystem


import (
	"context"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/proto"
)

func ChownCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session, beacon := con.ActiveTarget.GetInteractive()
	if session == nil && beacon == nil {
		return
	}

	filePath := args[0]

	if filePath == "" {
		con.PrintErrorf("Missing parameter: file or directory name\n")
		return
	}

	uid := args[1]

	if uid == "" {
		con.PrintErrorf("Missing parameter: user id\n")
		return
	}

	gid := args[2]

	if gid == "" {
		con.PrintErrorf("Missing parameter: group id\n")
		return
	}

	recursive, _ := cmd.Flags().GetBool("recursive")

	chown, err := con.Rpc.Chown(context.Background(), &phantompb.ChownReq{
		Request:   con.ActiveTarget.Request(cmd),
		Path:      filePath,
		Uid:       uid,
		Gid:       gid,
		Recursive: recursive,
	})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	if chown.Response != nil && chown.Response.Async {
		con.AddBeaconCallback(chown.Response.TaskID, func(task *clientpb.BeaconTask) {
			err = proto.Unmarshal(task.Response, chown)
			if err != nil {
				con.PrintErrorf("Failed to decode response %s\n", err)
				return
			}
			PrintChown(chown, con)
		})
		con.PrintAsyncResponse(chown.Response)
	} else {
		PrintChown(chown, con)
	}
}

func PrintChown(chown *phantompb.Chown, con *console.PhantomClient) {
	if chown.Response != nil && chown.Response.Err != "" {
		con.PrintErrorf("%s\n", chown.Response.Err)
		return
	}
	con.PrintInfof("%s\n", chown.Path)
}
