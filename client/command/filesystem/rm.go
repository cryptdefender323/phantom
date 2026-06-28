package filesystem


import (
	"context"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/proto"
)

func RmCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session, beacon := con.ActiveTarget.GetInteractive()
	if session == nil && beacon == nil {
		return
	}

	filePath := args[0]

	if filePath == "" {
		con.PrintErrorf("Missing parameter: file or directory name\n")
		return
	}

	recursive, _ := cmd.Flags().GetBool("recursive")
	force, _ := cmd.Flags().GetBool("force")

	rm, err := con.Rpc.Rm(context.Background(), &phantompb.RmReq{
		Request:   con.ActiveTarget.Request(cmd),
		Path:      filePath,
		Recursive: recursive,
		Force:     force,
	})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	if rm.Response != nil && rm.Response.Async {
		con.AddBeaconCallback(rm.Response.TaskID, func(task *clientpb.BeaconTask) {
			err = proto.Unmarshal(task.Response, rm)
			if err != nil {
				con.PrintErrorf("Failed to decode response %s\n", err)
				return
			}
			PrintRm(rm, con)
		})
		con.PrintAsyncResponse(rm.Response)
	} else {
		PrintRm(rm, con)
	}
}

func PrintRm(rm *phantompb.Rm, con *console.PhantomClient) {
	if rm.Response != nil && rm.Response.Err != "" {
		con.PrintErrorf("%s\n", rm.Response.Err)
		return
	}
	con.PrintInfof("%s\n", rm.Path)
}
