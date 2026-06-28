package ai


import (
	"github.com/cryptdefender3232/phantom/client/command/help"
	"github.com/cryptdefender3232/phantom/client/console"
	consts "github.com/cryptdefender3232/phantom/client/constants"
	"github.com/spf13/cobra"
)

func Commands(con *console.PhantomClient) []*cobra.Command {
	return []*cobra.Command{newAICommand(consts.PhantomCoreHelpGroup, con)}
}

func ServerCommands(con *console.PhantomClient) []*cobra.Command {
	return []*cobra.Command{newAICommand(consts.GenericHelpGroup, con)}
}

func newAICommand(groupID string, con *console.PhantomClient) *cobra.Command {
	return &cobra.Command{
		Use:     consts.AIStr,
		Short:   "Open the Phantom AI conversation TUI",
		Long:    help.GetHelpFor([]string{consts.AIStr}),
		Args:    cobra.NoArgs,
		GroupID: groupID,
		Run: func(cmd *cobra.Command, args []string) {
			AICmd(cmd, con, args)
		},
	}
}
