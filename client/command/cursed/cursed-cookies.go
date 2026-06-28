package cursed


import (
	"fmt"
	"os"
	"time"

	"encoding/json"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/overlord"
	"github.com/spf13/cobra"
)

func CursedCookiesCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	curse := selectCursedProcess(con)
	if curse == nil {
		return
	}
	con.Println()

	cookies, err := overlord.DumpCookies(curse, curse.DebugURL().String())
	if err != nil {
		con.PrintErrorf("Failed to dump cookies: %s\n", err)
		return
	}

	con.PrintInfof("Successfully dumped %d cookies\n", len(cookies))
	if len(cookies) == 0 {
		return
	}

	saveFile, _ := cmd.Flags().GetString("save")
	if saveFile == "" {
		saveFile = fmt.Sprintf("cookies-%s.json", time.Now().Format("20060102150405"))
	}

	jsonBytes, err := json.MarshalIndent(cookies, "", "  ")
	if err != nil {
		con.PrintErrorf("Failed to marshal cookies: %s\n", err)
		return
	}

	err = os.WriteFile(saveFile, jsonBytes, 0o600)
	if err != nil {
		con.PrintErrorf("Failed to save cookies: %s\n", err)
		return
	}

	con.PrintInfof("Saved to %s", saveFile)
	con.Println()
}
