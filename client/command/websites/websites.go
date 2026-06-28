package websites


import (
	"context"
	"sort"

	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/rsteube/carapace"
	"github.com/spf13/cobra"
)

const (
	fileSampleSize  = 512
	defaultMimeType = "application/octet-stream"
)

func WebsitesCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	if len(args) > 0 {
		websiteName := args[0]
		ListWebsiteContent(websiteName, con)
	} else {
		ListWebsites(cmd, con, args)
	}
}

func ListWebsites(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	websites, err := con.Rpc.Websites(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("Failed to list websites %s", err)
		return
	}
	if len(websites.Websites) < 1 {
		con.PrintInfof("No websites\n")
		return
	}
	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	tw.AppendHeader(table.Row{"Name", "Objects"})
	for _, site := range websites.Websites {
		tw.AppendRow(table.Row{site.Name, len(site.Contents)})
	}

	con.Println(tw.Render())
}

func ListWebsiteContent(websiteName string, con *console.PhantomClient) {
	website, err := con.Rpc.Website(context.Background(), &clientpb.Website{
		Name: websiteName,
	})
	if err != nil {
		con.PrintErrorf("Failed to list website content %s", err)
		return
	}
	if 0 < len(website.Contents) {
		PrintWebsite(website, con)
	} else {
		con.PrintInfof("No content for '%s'", websiteName)
	}
}

func PrintWebsite(web *clientpb.Website, con *console.PhantomClient) {
	con.Println(console.Clearln + console.Info + web.Name)
	con.Println()
	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	tw.AppendHeader(table.Row{
		"Path",
		"Content-type",
		"Size",
		"Original File",
		"SHA256",
	})
	sortedContents := []*clientpb.WebContent{}
	for _, content := range web.Contents {
		sortedContents = append(sortedContents, content)
	}
	sort.SliceStable(sortedContents, func(i, j int) bool {
		return sortedContents[i].Path < sortedContents[j].Path
	})
	for _, content := range sortedContents {
		tw.AppendRow(table.Row{
			content.Path,
			content.ContentType,
			content.Size,
			content.OriginalFile,
			content.Sha256,
		})
	}
	con.Println(tw.Render())
}

func WebsiteNameCompleter(con *console.PhantomClient) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		results := make([]string, 0)

		websites, err := con.Rpc.Websites(context.Background(), &commonpb.Empty{})
		if err != nil {
			return carapace.ActionMessage("Failed to list websites %s", err)
		}

		for _, ws := range websites.Websites {
			results = append(results, ws.Name)
		}

		if len(results) == 0 {
			return carapace.ActionMessage("no available websites")
		}

		return carapace.ActionValues(results...).Tag("websites").Usage("website name")
	})
}
