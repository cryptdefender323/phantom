package settings


import (
	"github.com/cryptdefender3232/phantom/client/assets"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/spf13/cobra"
)

func SettingsBeaconsAutoResultCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	var err error
	if con.Settings == nil {
		con.Settings, err = assets.LoadSettings()
		if err != nil {
			con.PrintErrorf("%s\n", err)
			return
		}
	}
	con.Settings.BeaconAutoResults = !con.Settings.BeaconAutoResults
	con.PrintInfof("Beacon Auto Result = %v\n", con.Settings.BeaconAutoResults)
}
