package reaction


import (
	"os"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/forms"
	"github.com/spf13/cobra"
)

func ReactionReloadCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	if _, err := os.Stat(GetReactionFilePath()); os.IsNotExist(err) {
		con.PrintErrorf("Missing reaction file %s\n", GetReactionFilePath())
		return
	}
	confirm := false
	_ = forms.Confirm("Reload reactions from disk?", &confirm)
	if !confirm {
		return
	}

	n, err := LoadReactions()
	if err != nil {
		con.PrintErrorf("Failed to load reactions: %s\n", err)
	}
	con.Println()
	con.PrintInfof("Reloaded %d reactions from disk\n", n)
}
