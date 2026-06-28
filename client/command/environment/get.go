package environment


import (
	"context"

	"google.golang.org/protobuf/proto"

	"github.com/spf13/cobra"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

func EnvGetCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session, beacon := con.ActiveTarget.GetInteractive()
	if session == nil && beacon == nil {
		return
	}

	var name string
	if len(args) > 0 {
		name = args[0]
	}

	envInfo, err := con.Rpc.GetEnv(context.Background(), &phantompb.EnvReq{
		Name:    name,
		Request: con.ActiveTarget.Request(cmd),
	})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	if envInfo.Response != nil && envInfo.Response.Async {
		con.AddBeaconCallback(envInfo.Response.TaskID, func(task *clientpb.BeaconTask) {
			err = proto.Unmarshal(task.Response, envInfo)
			if err != nil {
				con.PrintErrorf("Failed to decode response %s\n", err)
				return
			}
			PrintGetEnvInfo(envInfo, con)
		})
		con.PrintAsyncResponse(envInfo.Response)
	} else {
		PrintGetEnvInfo(envInfo, con)
	}
}

func PrintGetEnvInfo(envInfo *phantompb.EnvInfo, con *console.PhantomClient) {
	if envInfo.Response != nil && envInfo.Response.Err != "" {
		con.PrintErrorf("%s\n", envInfo.Response.Err)
		return
	}
	for _, envVar := range envInfo.Variables {
		con.Printf("%s=%s\n", envVar.Key, envVar.Value)
	}
}
