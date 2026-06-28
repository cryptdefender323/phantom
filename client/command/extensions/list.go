package extensions


import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"

	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
)


type ExtensionMatch struct {
	CommandName string
	Hash        string
	BinPath     string
}

func FindExtensionMatches(targetHashes []string) map[string]*ExtensionMatch {
	results := make(map[string]*ExtensionMatch)
	pathCache := make(map[string]*ExtensionMatch)

	for _, hash := range targetHashes {
		results[hash] = nil
	}

	for _, extCmd := range loadedExtensions {
		if extCmd == nil || len(extCmd.Files) == 0 {
			continue
		}

		for _, file := range extCmd.Files {
			fullPath := filepath.Join(extCmd.Manifest.RootPath, file.Path)

			var match *ExtensionMatch
			if cached, exists := pathCache[fullPath]; exists {
				match = cached
			} else {
				fileData, err := os.ReadFile(fullPath)
				if err != nil {
					continue
				}

				hashBytes := sha256.Sum256(fileData)
				fileHash := hex.EncodeToString(hashBytes[:])

				match = &ExtensionMatch{
					CommandName: extCmd.CommandName,
					Hash:        fileHash,
					BinPath:     fullPath,
				}
				pathCache[fullPath] = match
			}

			if slices.Contains(targetHashes, match.Hash) {
				results[match.Hash] = match
			}
		}
	}


	return results
}

func PrintExtensionMatches(matches map[string]*ExtensionMatch, con *console.PhantomClient) {
	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	tw.AppendHeader(table.Row{
		"Command Name",
		"Sha256 Hash",
		"Bin Path",
	})
	tw.SortBy([]table.SortBy{
		{Name: "Command Name", Mode: table.Asc},
	})

	for hash, match := range matches {
		if match != nil {
			tw.AppendRow(table.Row{
				match.CommandName,
				hash,
				match.BinPath,
			})
		} else {
			tw.AppendRow(table.Row{
				"",
				hash,
				"",
			})
		}
	}

	con.Println(tw.Render())
}

func ExtensionsListCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session := con.ActiveTarget.GetSessionInteractive()
	if session == nil {
		return
	}

	extList, err := con.Rpc.ListExtensions(context.Background(), &phantompb.ListExtensionsReq{
		Request: con.ActiveTarget.Request(cmd),
	})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}

	if extList.Response != nil && extList.Response.Err != "" {
		con.PrintErrorf("%s\n", extList.Response.Err)
		return
	}

	if len(extList.Names) == 0 {
		return
	}

	con.PrintInfof("Loaded extensions:\n\n")
	matches := FindExtensionMatches(extList.Names)
	PrintExtensionMatches(matches, con)
}
