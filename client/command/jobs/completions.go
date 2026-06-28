package jobs


import (
	"context"
	"sort"
	"strings"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/rsteube/carapace"
	"github.com/spf13/cobra"
)

func WebsiteNameCompleter(con *console.PhantomClient) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		websites, err := websiteNameValues(con)
		if err != nil {
			return carapace.ActionMessage("Failed to list websites %s", err)
		}
		if len(websites) == 0 {
			return carapace.ActionMessage("no available websites")
		}

		return carapace.ActionValues(websites...).Tag("websites").Usage("website name")
	})
}

func registerWebsiteFlagCompletion(cmd *cobra.Command, name string, con *console.PhantomClient) {
	if cmd == nil {
		return
	}
	if _, ok := cmd.GetFlagCompletionFunc(name); ok {
		return
	}
	if cmd.Flags().Lookup(name) == nil && cmd.PersistentFlags().Lookup(name) == nil {
		return
	}
	_ = cmd.RegisterFlagCompletionFunc(name, func(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		values, err := websiteNameValues(con)
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return filterCompletionValues(values, toComplete), cobra.ShellCompDirectiveNoFileComp
	})
}

func websiteNameValues(con *console.PhantomClient) ([]string, error) {
	results := make([]string, 0)
	if con == nil || con.Rpc == nil {
		return results, nil
	}

	websites, err := con.Rpc.Websites(context.Background(), &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	for _, ws := range websites.Websites {
		results = append(results, ws.Name)
	}
	sort.Strings(results)
	return results, nil
}

func filterCompletionValues(values []string, prefix string) []string {
	if prefix == "" {
		return values
	}

	filtered := make([]string, 0, len(values))
	for _, value := range values {
		candidate := value
		if tab := strings.IndexByte(value, '\t'); tab >= 0 {
			candidate = value[:tab]
		}
		if strings.HasPrefix(candidate, prefix) {
			filtered = append(filtered, value)
		}
	}

	return filtered
}
