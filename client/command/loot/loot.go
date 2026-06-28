package loot


import (
	"context"
	"errors"
	"os"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"

	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/forms"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/util"
)

func LootCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	allLoot, err := con.Rpc.LootAll(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("Failed to fetch loot %s\n", err)
		return
	}
	PrintAllFileLootTable(allLoot, con)
}

func PrintAllFileLootTable(allLoot *clientpb.AllLoot, con *console.PhantomClient) {
	if allLoot == nil || len(allLoot.Loot) == 0 {
		con.PrintInfof("No loot 🙁\n")
		return
	}
	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	tw.AppendHeader(table.Row{
		"ID",
		"Name",
		"File Name",
		"Type",
		"Size",
	})
	for _, loot := range allLoot.Loot {
		if loot.File != nil {
			tw.AppendRow(table.Row{
				strings.Split(loot.ID, "-")[0],
				loot.Name,
				loot.File.Name,
				fileTypeToStr(loot.FileType),
				util.ByteCountBinary(loot.Size),
			})
		}
	}
	con.Printf("%s\n", tw.Render())
}

func PrintLootFile(loot *clientpb.Loot, con *console.PhantomClient) {
	if loot.File == nil {
		return
	}
	if loot.File.Name != "" {
		con.PrintInfof("%s %s\n\n", console.StyleBold.Render("File Name:"), loot.File.Name)
	}
	if loot.File.Data != nil && 0 < len(loot.File.Data) {
		if loot.FileType == clientpb.FileType_TEXT || isText(loot.File.Data) {
			con.Printf("%s\n", string(loot.File.Data))
		} else {
			con.PrintInfof("<%d bytes of binary data>\n", len(loot.File.Data))
		}
	} else {
		con.PrintInfof("No file data\n")
	}
}

func saveLootToDisk(cmd *cobra.Command, loot *clientpb.Loot) (string, error) {
	if loot.File == nil {
		return "", errors.New("loot does not contain a file")
	}

	saveTo, _ := cmd.Flags().GetString("save")
	fi, err := os.Stat(saveTo)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	if err == nil && fi.IsDir() {
		saveTo = path.Join(saveTo, path.Base(loot.File.Name))
	}
	if _, err := os.Stat(saveTo); err == nil {
		overwrite := false
		_ = forms.Confirm("Overwrite local file?", &overwrite)
		if !overwrite {
			return "", nil
		}
	}
	err = os.WriteFile(saveTo, loot.File.Data, 0o600)
	return saveTo, err
}

func fileTypeToStr(value clientpb.FileType) string {
	switch value {
	case clientpb.FileType_BINARY:
		return "Binary"
	case clientpb.FileType_TEXT:
		return "Text"
	default:
		return ""
	}
}

func lootFileTypeFromHumanStr(value string) (clientpb.FileType, error) {
	switch strings.ToLower(value) {

	case "b":
		fallthrough
	case "bin":
		fallthrough
	case "binary":
		return clientpb.FileType_BINARY, nil

	case "t":
		fallthrough
	case "utf-8":
		fallthrough
	case "utf8":
		fallthrough
	case "txt":
		fallthrough
	case "text":
		return clientpb.FileType_TEXT, nil

	default:
		return -1, ErrInvalidFileType
	}
}


var textExt = map[string]bool{
	".css": false,
	".js":  false,
	".svg": false,
}

func isTextFile(filePath string) bool {
	if isText, found := textExt[path.Ext(filePath)]; found {
		return isText
	}

	f, err := os.Open(filePath)
	if err != nil {
		return false
	}
	defer f.Close()

	var buf [1024]byte
	n, err := f.Read(buf[0:])
	if err != nil {
		return false
	}

	return isText(buf[0:n])
}

func isText(sample []byte) bool {
	const max = 1024
	if len(sample) > max {
		sample = sample[0:max]
	}
	for i, c := range string(sample) {
		if i+utf8.UTFMax > len(sample) {
			break
		}
		if c == 0xFFFD || c < ' ' && c != '\n' && c != '\t' && c != '\f' && c != '\r' {
			return false
		}
	}
	return true
}
