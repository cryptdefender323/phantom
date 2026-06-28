package loot


import (
	"context"

	"github.com/spf13/cobra"

	"github.com/cryptdefender3232/phantom/client/console"
)

func LootRmCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	loot, err := SelectLoot(cmd, con.Rpc)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}

	_, err = con.Rpc.LootRm(context.Background(), loot)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	con.Println()
	con.PrintInfof("Removed loot from server\n")
}
