package cli


import (
	"fmt"
	"os"

	"github.com/cryptdefender3232/phantom/client/assets"
	"github.com/rsteube/carapace"
	"github.com/spf13/cobra"
)

func importCmd() *cobra.Command {
	cmdImport := &cobra.Command{
		Use:   "import",
		Short: "Import a client configuration file",
		Long:  `import [config files]`,
		Run: func(cmd *cobra.Command, args []string) {
			if 0 < len(args) {
				for _, arg := range args {
					conf, err := assets.ReadConfig(arg)
					if err != nil {
						fmt.Printf("[!] %s\n", err)
						os.Exit(3)
					}
					assets.SaveConfig(conf)
				}
			} else {
				fmt.Printf("Missing config file path, see --help")
			}
		},
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			return []string{}, cobra.ShellCompDirectiveDefault
		},
	}

	carapace.Gen(cmdImport).PositionalCompletion(carapace.ActionFiles().Tag("server configuration"))

	return cmdImport
}
