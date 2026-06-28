package use


import (
	"github.com/spf13/cobra"

	"github.com/cryptdefender3232/phantom/client/command/sessions"
	"github.com/cryptdefender3232/phantom/client/console"
)

func UseSessionCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session, err := sessions.SelectSession(false, con)
	if session != nil {
		con.ActiveTarget.Set(session, nil)
		con.PrintInfof("Active session %s (%s)\n", session.Name, session.ID)
	} else if err != nil {
		switch err {
		case sessions.ErrNoSessions:
			con.PrintErrorf("No sessions available\n")
		case sessions.ErrNoSelection:
			con.PrintErrorf("No session selected\n")
		default:
			con.PrintErrorf("%s\n", err)
		}
	}
}
