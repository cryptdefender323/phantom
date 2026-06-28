package privilege


import (
	"context"

	"google.golang.org/protobuf/proto"

	"github.com/spf13/cobra"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

func RunAsCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session, beacon := con.ActiveTarget.GetInteractive()
	if session == nil && beacon == nil {
		return
	}

	username, _ := cmd.Flags().GetString("username")
	password, _ := cmd.Flags().GetString("password")
	domain, _ := cmd.Flags().GetString("domain")
	showWindow, _ := cmd.Flags().GetBool("show-window")
	process, _ := cmd.Flags().GetString("process")
	arguments, _ := cmd.Flags().GetString("args")
	netonly, _ := cmd.Flags().GetBool("net-only")

	if username == "" {
		con.PrintErrorf("Please specify a username\n")
		return
	}

	if process == "" {
		con.PrintErrorf("Please specify a process path\n")
		return
	}

	runAs, err := con.Rpc.RunAs(context.Background(), &phantompb.RunAsReq{
		Request:     con.ActiveTarget.Request(cmd),
		Username:    username,
		ProcessName: process,
		Args:        arguments,
		Domain:      domain,
		Password:    password,
		HideWindow:  !showWindow,
		NetOnly:     netonly,
	})
	if err != nil {
		con.PrintErrorf("%s", err)
		return
	}

	name := getName(session, beacon)
	if runAs.Response != nil && runAs.Response.Async {
		con.AddBeaconCallback(runAs.Response.TaskID, func(task *clientpb.BeaconTask) {
			err = proto.Unmarshal(task.Response, runAs)
			if err != nil {
				con.PrintErrorf("Failed to decode response %s\n", err)
				return
			}
			PrintRunAs(runAs, process, arguments, name, con)
		})
		con.PrintAsyncResponse(runAs.Response)
	} else {
		PrintRunAs(runAs, process, arguments, name, con)
	}
}

func PrintRunAs(runAs *phantompb.RunAs, process string, args string, name string, con *console.PhantomClient) {
	if runAs.Response != nil && runAs.Response.GetErr() != "" {
		con.PrintErrorf("%s\n", runAs.Response.GetErr())
		return
	}
	con.PrintInfof("Successfully ran %s %s on %s\n", process, args, name)
}

func getName(session *clientpb.Session, beacon *clientpb.Beacon) string {
	if session != nil {
		return session.Name
	}
	if beacon != nil {
		return beacon.Name
	}
	panic("no session or beacon")
}
