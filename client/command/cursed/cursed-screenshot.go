package cursed


import (
	"fmt"
	"os"
	"time"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/overlord"
	"github.com/spf13/cobra"
)

func CursedScreenshotCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	curse := selectCursedProcess(con)
	if curse == nil {
		return
	}
	con.Println()
	con.PrintInfof("Querying debug targets ... ")
	targets, err := overlord.QueryDebugTargets(curse.DebugURL().String())
	con.Printf(console.Clearln + "\r")
	if err != nil {
		con.PrintErrorf("Failed to query debug targets: %s\n", err)
		return
	}
	target := selectDebugTarget(targets, con)
	if target == nil {
		return
	}
	con.PrintInfof("Taking a screenshot of '%s' ... \n\n", target.Title)
	quality, _ := cmd.Flags().GetInt64("quality")
	if quality < 1 || quality > 100 {
		con.PrintErrorf("Invalid quality value, must be between 1 and 100\n")
		return
	}
	data, err := overlord.Screenshot(curse, target.WebSocketDebuggerURL, target.ID, quality)
	if err != nil {
		con.PrintErrorf("Failed to take screenshot: %s\n", err)
		return
	}
	saveFile, _ := cmd.Flags().GetString("save")
	if saveFile == "" {
		saveFile = fmt.Sprintf("screenshot-%s.png", time.Now().Format("20060102150405"))
	}
	err = os.WriteFile(saveFile, data, 0o644)
	if err != nil {
		con.PrintErrorf("Failed to save screenshot: %s\n", err)
		return
	}
	con.PrintInfof("Screenshot saved to %s\n", saveFile)
}
