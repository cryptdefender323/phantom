package completers


import (
	"net"

	"github.com/rsteube/carapace"
	"github.com/spf13/cobra"
)

func ClientInterfacesCompleter() carapace.Action {
	return carapace.ActionCallback(func(_ carapace.Context) carapace.Action {
		ifaces, err := net.Interfaces()
		if err != nil {
			return carapace.ActionMessage("failed to get net interfaces: %s", err.Error())
		}

		results := make([]string, 0)

		for _, i := range ifaces {
			addrs, err := i.Addrs()
			if err != nil {
				continue
			}

			for _, a := range addrs {
				switch v := a.(type) {
				case *net.IPAddr:
					results = append(results, v.IP.String())
				case *net.IPNet:
					results = append(results, v.IP.String())
				default:
					results = append(results, v.String())
				}
			}
		}

		return carapace.ActionValues(results...).Tag("client interfaces").NoSpace(':')
	})
}

func LocalProxyCompleter() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		prefix := ""

		hostPort := carapace.ActionMultiParts(":", func(c carapace.Context) carapace.Action {
			switch len(c.Parts) {
			case 0:
				return ClientInterfacesCompleter()
			case 1:
				return carapace.ActionMessage("server port")
			default:
				return carapace.ActionValues()
			}
		})

		return carapace.ActionMultiParts("://", func(c carapace.Context) carapace.Action {
			switch len(c.Parts) {
			case 0:
				return carapace.ActionValues("http", "https").Tag("proxy protocols").Suffix("://")
			case 1:
				return hostPort
			default:
				return carapace.ActionValues()
			}
		}).Invoke(c).Prefix(prefix).ToA()
	})
}

func LocalFilePathCompleter() carapace.Action {
	return carapace.ActionFiles().Tag("local file path")
}

func RegisterLocalFilePathFlagCompletion(cmd *cobra.Command, name string) {
	if cmd == nil {
		return
	}
	if _, ok := cmd.GetFlagCompletionFunc(name); ok {
		return
	}
	if cmd.Flags().Lookup(name) == nil && cmd.PersistentFlags().Lookup(name) == nil {
		return
	}
	_ = cmd.RegisterFlagCompletionFunc(name, func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
		return nil, cobra.ShellCompDirectiveDefault
	})
}

func RegisterLocalFilePathFlagCompletions(cmd *cobra.Command, names ...string) {
	for _, name := range names {
		RegisterLocalFilePathFlagCompletion(cmd, name)
	}
}

func RegisterLocalFilePathPositionalCompletion(cmd *cobra.Command, index int) {
	if cmd == nil || index < 0 {
		return
	}
	if cmd.ValidArgsFunction != nil {
		return
	}
	cmd.ValidArgsFunction = func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		if len(args) == index {
			return nil, cobra.ShellCompDirectiveDefault
		}
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
}

func RegisterLocalFilePathPositionalAnyCompletion(cmd *cobra.Command) {
	if cmd == nil {
		return
	}
	if cmd.ValidArgsFunction != nil {
		return
	}
	cmd.ValidArgsFunction = func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
		return nil, cobra.ShellCompDirectiveDefault
	}
}
