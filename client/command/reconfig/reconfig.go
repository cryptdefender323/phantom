package reconfig


import (
	"context"
	"net/url"
	"time"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/forms"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/proto"
)

func ReconfigCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session, beacon := con.ActiveTarget.GetInteractive()
	if session == nil && beacon == nil {
		return
	}

	var err error
	var reconnectInterval time.Duration
	interval, _ := cmd.Flags().GetString("reconnect-interval")

	if interval != "" {
		reconnectInterval, err = time.ParseDuration(interval)
		if err != nil {
			con.PrintErrorf("Invalid reconnect interval: %s\n", err)
			return
		}
	}

	var beaconInterval time.Duration
	var beaconJitter time.Duration
	binterval, _ := cmd.Flags().GetString("beacon-interval")
	bjitter, _ := cmd.Flags().GetString("beacon-jitter")
	C2URI, _ := cmd.Flags().GetString("c2-uri")

	if beacon != nil {
		if binterval != "" {
			beaconInterval, err = time.ParseDuration(binterval)
			if err != nil {
				con.PrintErrorf("Invalid beacon interval: %s\n", err)
				return
			}
		}
		if bjitter != "" {
			beaconJitter, err = time.ParseDuration(bjitter)
			if err != nil {
				con.PrintErrorf("Invalid beacon jitter: %s\n", err)
				return
			}
			if beaconInterval == 0 && beaconJitter != 0 {
				con.PrintInfof("Modified beacon jitter will take effect after next check-in\n")
			}
		}
	}

	if C2URI != "" {
		newURI, err := url.Parse(C2URI)
		if err != nil || newURI.Scheme == "" || newURI.Host == "" {
			con.PrintErrorf("Invalid C2 URI: %s (expected format: protocol://host:port)\n", C2URI)
			return
		}

		var activeC2 string
		if beacon != nil {
			activeC2 = beacon.ActiveC2
		} else if session != nil {
			activeC2 = session.ActiveC2
		}

		if activeC2 != "" {
			currentURI, err := url.Parse(activeC2)
			if err == nil {
				if newURI.Scheme != currentURI.Scheme {
					confirm := false
					con.PrintWarnf("Switching protocol from %s to %s. This will only work if the protocol was included in the compiled implant. If it was NOT included, YOU WILL LOSE THE BEACON CONNECTION PERMANENTLY.\n",
						currentURI.Scheme, newURI.Scheme)
					_ = forms.Confirm("Do you want to continue?", &confirm)
					if !confirm {
						return
					}
				}
				if newURI.Hostname() != currentURI.Hostname() {
					con.PrintWarnf("Switching to a different host (%s -> %s). This only works if both servers share the same crypto keys.\n",
						currentURI.Hostname(), newURI.Hostname())
					confirm := false
					_ = forms.Confirm("Do you want to continue?", &confirm)
					if !confirm {
						return
					}
				}
			}
		}

		con.PrintInfof("Updating C2 endpoint to: %s\n", C2URI)
	}

	reconfig, err := con.Rpc.Reconfigure(context.Background(), &phantompb.ReconfigureReq{
		ReconnectInterval: int64(reconnectInterval),
		BeaconInterval:    int64(beaconInterval),
		BeaconJitter:      int64(beaconJitter),
		C2URI:             C2URI,
		Request:           con.ActiveTarget.Request(cmd),
	})
	if err != nil {
		con.PrintWarnf("%s\n", err)
		return
	}
	if reconfig.Response != nil && reconfig.Response.Async {
		con.AddBeaconCallback(reconfig.Response.TaskID, func(task *clientpb.BeaconTask) {
			err = proto.Unmarshal(task.Response, reconfig)
			if err != nil {
				con.PrintErrorf("Failed to decode response %s\n", err)
				return
			}
			con.PrintInfof("Reconfigured beacon\n")
		})
		con.PrintAsyncResponse(reconfig.Response)
	} else {
		con.PrintInfof("Reconfiguration complete\n")
	}
}
