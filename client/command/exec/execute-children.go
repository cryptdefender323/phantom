package exec


import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/proto"
)

func ExecuteChildrenCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session, beacon := con.ActiveTarget.GetInteractive()
	if session == nil && beacon == nil {
		return
	}

	ctrl := make(chan bool)
	con.SpinUntil("Querying execute children ...", ctrl)
	execChildren, err := con.Rpc.ExecuteChildren(context.Background(), &phantompb.ExecuteChildrenReq{
		Request: con.ActiveTarget.Request(cmd),
	})
	ctrl <- true
	<-ctrl
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}

	if execChildren.Response != nil && execChildren.Response.Async {
		con.AddBeaconCallback(execChildren.Response.TaskID, func(task *clientpb.BeaconTask) {
			err = proto.Unmarshal(task.Response, execChildren)
			if err != nil {
				con.PrintErrorf("Failed to decode response %s\n", err)
				return
			}
			PrintExecuteChildren(execChildren, con)
		})
		con.PrintAsyncResponse(execChildren.Response)
		return
	}

	PrintExecuteChildren(execChildren, con)
}

func PrintExecuteChildren(execChildren *phantompb.ExecuteChildren, con *console.PhantomClient) {
	if execChildren == nil || len(execChildren.Children) == 0 {
		con.PrintInfof("No tracked background execute children\n")
		return
	}

	children := append([]*phantompb.ExecuteChild(nil), execChildren.Children...)
	sort.Slice(children, func(i, j int) bool {
		return children[i].StartTime < children[j].StartTime
	})

	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	tw.AppendHeader(table.Row{"pid", "state", "exit", "started", "command", "stdout", "stderr"})

	for _, child := range children {
		state := "running"
		exitCode := "-"
		if child.Exited {
			state = "exited"
			exitCode = fmt.Sprintf("%d", child.ExitCode)
		}

		started := "-"
		if child.StartTime != 0 {
			started = time.Unix(child.StartTime, 0).Local().Format("2006-01-02 15:04:05")
		}

		command := strings.TrimSpace(fmt.Sprintf("%s %s", child.Path, strings.Join(child.Args, " ")))
		tw.AppendRow(table.Row{child.Pid, state, exitCode, started, command, child.Stdout, child.Stderr})
	}

	con.Printf("%s\n", tw.Render())
}
