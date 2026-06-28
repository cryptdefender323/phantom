package generate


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

type ImplantBuildFilter struct {
	GOOS    string
	GOARCH  string
	Beacon  bool
	Session bool
	Format  string
	Debug   bool
}

func ImplantsCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	builds, err := con.Rpc.ImplantBuilds(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	implantBuildFilters := ImplantBuildFilter{}

	if 0 < len(builds.Configs) {
		PrintImplantBuilds(builds, implantBuildFilters, con)
	} else {
		con.PrintInfof("No implant builds\n")
	}
}

func PrintImplantBuilds(builds *clientpb.ImplantBuilds, filters ImplantBuildFilter, con *console.PhantomClient) {
	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))
	tw.AppendHeader(table.Row{
		"Name",
		"Implant Type",
		"Template",
		"OS/Arch",
		"Format",
		"Command & Control",
		"Debug",
		"C2 Config",
		"ID",
		"Stage",
	})
	tw.SortBy([]table.SortBy{
		{Name: "Name", Mode: table.Asc},
	})

	for phantomName, config := range builds.Configs {
		if filters.GOOS != "" && config.GOOS != filters.GOOS {
			continue
		}
		if filters.GOARCH != "" && config.GOARCH != filters.GOARCH {
			continue
		}
		if filters.Beacon && !config.IsBeacon {
			continue
		}
		if filters.Session && config.IsBeacon {
			continue
		}
		if filters.Debug && config.Debug {
			continue
		}
		if filters.Format != "" && (!strings.EqualFold(config.Format.String(), filters.Format) ||
			!strings.HasPrefix(strings.ToLower(config.Format.String()), strings.ToLower(filters.Format))) {
			continue
		}

		implantType := ""
		if builds.ResourceIDs[phantomName].Type != "" {
			implantType = builds.ResourceIDs[phantomName].Type
		}

		if config.IsBeacon {
			implantType += "beacon"
		} else {
			implantType += "session"
		}
		c2URLs := []string{}
		for index, c2 := range config.C2 {
			c2URLs = append(c2URLs, fmt.Sprintf("[%d] %s", index+1, c2.URL))
		}
		if config.TemplateName == "" {
			config.TemplateName = "phantom"
		}
		tw.AppendRow(table.Row{
			phantomName,
			implantType,
			config.TemplateName,
			fmt.Sprintf("%s/%s", config.GOOS, config.GOARCH),
			config.Format,
			strings.Join(c2URLs, "\n"),
			fmt.Sprintf("%v", config.Debug),
			fmt.Sprintf("%s", config.HTTPC2ConfigName),
			fmt.Sprintf("%v", builds.ResourceIDs[phantomName].Value),
			fmt.Sprintf("%v", builds.Staged[phantomName]),
		})
	}

	con.Println(tw.Render())
	con.Println("\n")
}

func ImplantBuildNameCompleter(con *console.PhantomClient) carapace.Action {
	comps := func(ctx carapace.Context) carapace.Action {
		var action carapace.Action

		builds, err := con.Rpc.ImplantBuilds(context.Background(), &commonpb.Empty{})
		if err != nil {
			return carapace.ActionMessage("failed to get implant builds: %s", err.Error())
		}

		filters := &ImplantBuildFilter{}

		results := []string{}
		sessions := []string{}

		for name, config := range builds.Configs {
			if filters.GOOS != "" && config.GOOS != filters.GOOS {
				continue
			}
			if filters.GOARCH != "" && config.GOARCH != filters.GOARCH {
				continue
			}
			if filters.Beacon && !config.IsBeacon {
				continue
			}
			if filters.Session && config.IsBeacon {
				continue
			}
			if filters.Debug && config.Debug {
				continue
			}
			if filters.Format != "" && !strings.EqualFold(config.Format.String(), filters.Format) {
				continue
			}

			osArch := fmt.Sprintf("[%s/%s]", config.GOOS, config.GOARCH)
			buildFormat := config.Format.String()

			profileType := ""
			if config.IsBeacon {
				profileType = "(B)"
			} else {
				profileType = "(S)"
			}

			var domains []string
			for _, c2 := range config.C2 {
				domains = append(domains, c2.GetURL())
			}

			desc := fmt.Sprintf("%s %s %s %s", profileType, osArch, buildFormat, strings.Join(domains, ","))

			if config.IsBeacon {
				results = append(results, name)
				results = append(results, desc)
			} else {
				sessions = append(sessions, name)
				sessions = append(sessions, desc)
			}
		}

		return action.Invoke(ctx).Merge(
			carapace.ActionValuesDescribed(sessions...).Tag("session builds").Invoke(ctx),
			carapace.ActionValuesDescribed(results...).Tag("beacon builds").Invoke(ctx),
		).ToA()
	}

	return carapace.ActionCallback(comps)
}

func ImplantBuildByName(name string, con *console.PhantomClient) *clientpb.ImplantConfig {
	builds, err := con.Rpc.ImplantBuilds(context.Background(), &commonpb.Empty{})
	if err != nil {
		return nil
	}
	for phantomName, build := range builds.Configs {
		if phantomName == name {
			return build
		}
	}
	return nil
}
