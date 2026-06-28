package cli


import (
	"fmt"

	"github.com/cryptdefender3232/phantom/server/assets"
	"github.com/spf13/cobra"
)

var unpackCmd = &cobra.Command{
	Use:   "unpack",
	Short: "Unpack assets and exit",
	Long:  ``,
	Run: func(cmd *cobra.Command, args []string) {

		force, err := cmd.Flags().GetBool(forceFlagStr)
		if err != nil {
			fmt.Printf("Failed to parse --%s flag %s\n", forceFlagStr, err)
			return
		}

		assets.Setup(force, true)
	},
}
