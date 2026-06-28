package creds


import (
	"context"
	"fmt"
	"strings"

	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/rsteube/carapace"
	"github.com/spf13/cobra"
)

func CredsCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	creds, err := con.Rpc.Creds(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	if len(creds.Credentials) == 0 {
		con.PrintInfof("No credentials 🙁\n")
		return
	}
	PrintCreds(creds.Credentials, con)
}

func PrintCreds(creds []*clientpb.Credential, con *console.PhantomClient) {
	collections := make(map[string][]*clientpb.Credential)
	for _, cred := range creds {
		collections[cred.Collection] = append(collections[cred.Collection], cred)
	}
	for collection, creds := range collections {
		printCollection(collection, creds, con)
		con.Println()
	}
}

func printCollection(collection string, creds []*clientpb.Credential, con *console.PhantomClient) {
	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	if collection != "" {
		tw.SetTitle(console.StyleBold.Render(collection))
	} else {
		tw.SetTitle(console.StyleBold.Render("Default Collection"))
	}
	tw.AppendHeader(table.Row{
		"ID",
		"Username",
		"Plaintext",
		"Hash",
		"Hash Type",
		"Cracked",
	})
	for _, cred := range creds {
		tw.AppendRow(table.Row{
			strings.Split(cred.ID, "-")[0],
			cred.Username,
			cred.Plaintext,
			cred.Hash,
			cred.HashType,
			cred.IsCracked,
		})
	}
	con.Printf("%s\n", tw.Render())
}

func CredsHashTypeCompleter(con *console.PhantomClient) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		results := make([]string, 0)

		for hashType, desc := range hashTypes {
			results = append(results, hashType)
			results = append(results, desc)
		}

		return carapace.ActionValuesDescribed(results...).Tag("hash types")
	})
}

func CredsHashFileFormatCompleter(con *console.PhantomClient) carapace.Action {
	return carapace.ActionValuesDescribed(
		UserColonHashNewlineFormat, "One hash per line.",
		HashNewlineFormat, "A file containing lines of 'username:hash' pairs.",
		CSVFormat, "A CSV file containing 'username,hash' pairs (additional columns ignored).",
	).Tag("hash file formats")
}

func CredsCollectionCompleter(con *console.PhantomClient) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		results := make([]string, 0)

		creds, err := con.Rpc.Creds(context.Background(), &commonpb.Empty{})
		if err != nil {
			return carapace.ActionMessage("failed to fetch credentials: %s", err.Error())
		}
		if len(creds.Credentials) == 0 {
			return carapace.Action{}
		}

		for _, cred := range creds.Credentials {
			if cred.Collection != "" {
				results = append(results, cred.Collection)
			}
		}

		return carapace.ActionValues(results...).Tag("creds collections")
	})
}

func CredsCredentialIDCompleter(con *console.PhantomClient) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		results := make([]string, 0)

		creds, err := con.Rpc.Creds(context.Background(), &commonpb.Empty{})
		if err != nil {
			return carapace.ActionMessage("failed to fetch credentials: %s", err.Error())
		}
		if len(creds.Credentials) == 0 {
			return carapace.Action{}
		}

		for _, cred := range creds.Credentials {
			results = append(results, cred.ID)

			var hostID string
			if cred.OriginHostUUID != "" {
				if len(cred.OriginHostUUID) > 8 {
					hostID = cred.OriginHostUUID[8:]
				} else {
					hostID = cred.OriginHostUUID
				}
			} else {
				hostID = "None"
			}

			var username string
			if cred.Username != "" {
				username = fmt.Sprintf(" (user: %s)", cred.Username)
			}

			var cracked string
			if cred.IsCracked {
				cracked = "[C]"
			} else {
				cracked = "[ ]"
			}

			desc := fmt.Sprintf("[Host: %s] ( %s ) %s%s", hostID, cred.HashType.String(), cracked, username)
			results = append(results, desc)

		}

		return carapace.ActionValuesDescribed(results...).Tag("credentials")
	})
}
