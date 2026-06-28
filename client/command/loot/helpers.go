package loot


import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/cryptdefender3232/phantom/client/forms"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/rpcpb"
)

var (
	ErrInvalidFileType = errors.New("invalid file type")
	ErrInvalidLootType = errors.New("invalid loot type")
	ErrNoLootFileData = errors.New("no loot file data")
)

func AddLootFile(rpc rpcpb.PhantomRPCClient, name string, fileName string, data []byte, isCredential bool) error {
	if len(data) < 1 {
		return ErrNoLootFileData
	}

	var lootFileType clientpb.FileType
	if isText(data) || strings.HasSuffix(fileName, ".txt") {
		lootFileType = clientpb.FileType_TEXT
	} else {
		lootFileType = clientpb.FileType_BINARY
	}
	loot := &clientpb.Loot{
		Name:     name,
		FileType: lootFileType,
		File: &commonpb.File{
			Name: filepath.Base(fileName),
			Data: data,
		},
	}

	_, err := rpc.LootAdd(context.Background(), loot)
	return err
}

func SelectLoot(cmd *cobra.Command, rpc rpcpb.PhantomRPCClient) (*clientpb.Loot, error) {
	var allLoot *clientpb.AllLoot
	var err error

	allLoot, err = rpc.LootAll(context.Background(), &commonpb.Empty{})
	if err != nil {
		return nil, err
	}

	buf := bytes.NewBufferString("")
	table := tabwriter.NewWriter(buf, 0, 2, 2, ' ', 0)
	for _, loot := range allLoot.Loot {
		filename := ""
		if loot.File != nil {
			filename = loot.File.Name
		}
		if loot.Name == filename {
			fmt.Fprintf(table, "%s\t%s\t\n", loot.Name, loot.ID)
		} else {
			fmt.Fprintf(table, "%s\t(File name: %s)\t%s\t\n", loot.Name, filename, loot.ID)
		}
	}
	table.Flush()
	options := strings.Split(buf.String(), "\n")
	options = options[:len(options)-1]
	if len(options) == 0 {
		return nil, errors.New("no loot to select from")
	}

	selected := ""
	err = forms.Select("Select a piece of loot:", options, &selected)
	if err != nil {
		return nil, err
	}
	for index, value := range options {
		if value == selected {
			return allLoot.Loot[index], nil
		}
	}
	return nil, errors.New("loot not found")
}
