package sessions


import (
	"context"

	"github.com/cryptdefender3232/phantom/client/command/kill"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/spf13/cobra"
)

func SessionsPruneCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	sessions, err := con.Rpc.GetSessions(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	if len(sessions.GetSessions()) == 0 {
		con.PrintInfof("No sessions to prune\n")
		return
	}
	for _, session := range sessions.GetSessions() {
		if session.IsDead {
			con.Printf("Pruning session %s ... ", session.ID)
			err = kill.KillSession(session, cmd, con)
			if err != nil {
				con.Printf("failed!\n")
				con.PrintErrorf("%s\n", err)
			} else {
				con.Printf("done!\n")
			}
		}
	}
}
