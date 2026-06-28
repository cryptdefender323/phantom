package loot


import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
)

func LootAddLocalCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	localPath := args[0]
	if _, err := os.Stat(localPath); os.IsNotExist(err) {
		con.PrintErrorf("Path '%s' not found\n", localPath)
		return
	}

	name, _ := cmd.Flags().GetString("name")
	if name == "" {
		name = path.Base(localPath)
	}

	var lootFileType clientpb.FileType
	if isTextFile(localPath) {
		lootFileType = clientpb.FileType_TEXT
	} else {
		lootFileType = clientpb.FileType_BINARY
	}

	data, err := os.ReadFile(localPath)
	if err != nil {
		con.PrintErrorf("Failed to read file %s\n", err)
		return
	}

	loot := &clientpb.Loot{
		Name:     name,
		FileType: lootFileType,
		File: &commonpb.File{
			Name: filepath.Base(localPath),
			Data: data,
		},
	}

	ctrl := make(chan bool)
	con.SpinUntil(fmt.Sprintf("Uploading loot from %s", localPath), ctrl)
	loot, err = con.Rpc.LootAdd(context.Background(), loot)
	ctrl <- true
	<-ctrl
	if err != nil {
		con.PrintErrorf("%s\n", err)
	}

	con.PrintInfof("Successfully added loot to server (%s)\n", loot.ID)
}
