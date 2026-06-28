package use


import (
	"github.com/spf13/cobra"

	"github.com/cryptdefender3232/phantom/client/command/beacons"
	"github.com/cryptdefender3232/phantom/client/console"
)

func UseBeaconCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	beacon, err := beacons.SelectBeacon(con)
	if beacon != nil {
		con.ActiveTarget.Set(nil, beacon)
		con.PrintInfof("Active beacon %s (%s)\n", beacon.Name, beacon.ID)
	} else if err != nil {
		switch err {
		case beacons.ErrNoBeacons:
			con.PrintErrorf("No beacon available\n")
		case beacons.ErrNoSelection:
			con.PrintErrorf("No beacon selected\n")
		default:
			con.PrintErrorf("%s\n", err)
		}
	}
}
