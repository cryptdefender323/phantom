package wireguard


import (
	"context"
	"fmt"
	"strconv"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/rsteube/carapace"
	"github.com/spf13/cobra"
)

func WGPortFwdRmCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session := con.ActiveTarget.GetSessionInteractive()
	if session == nil {
		return
	}
	if session.Transport != "wg" {
		con.PrintErrorf("This command is only supported for WireGuard implants")
		return
	}

	fwdID, err := strconv.Atoi(args[0])
	if err != nil {
		con.PrintErrorf("Error converting portforward ID (%s) to int: %s", args[0], err.Error())
		return
	}

	stopReq, err := con.Rpc.WGStopPortForward(context.Background(), &phantompb.WGPortForwardStopReq{
		ID:      int32(fwdID),
		Request: con.ActiveTarget.Request(cmd),
	})
	if err != nil {
		con.PrintErrorf("Error: %v", err)
		return
	}

	if stopReq.Response != nil && stopReq.Response.Err != "" {
		con.PrintErrorf("Error: %v\n", stopReq.Response.Err)
		return
	}

	if stopReq.Forwarder != nil {
		con.PrintInfof("Removed port forwarding rule %s -> %s\n", stopReq.Forwarder.LocalAddr, stopReq.Forwarder.RemoteAddr)
	}
}

func PortfwdIDCompleter(con *console.PhantomClient) carapace.Action {
	callback := func(_ carapace.Context) carapace.Action {
		results := make([]string, 0)

		fwdList, err := con.Rpc.WGListForwarders(context.Background(), &phantompb.WGTCPForwardersReq{
			Request: con.ActiveTarget.Request(con.App.ActiveMenu().Root()),
		})
		if err != nil {
			return carapace.ActionMessage("failed to get Wireguard port forwarders: %s", err.Error())
		}

		for _, fwd := range fwdList.Forwarders {
			results = append(results, strconv.Itoa(int(fwd.ID)))
			results = append(results, fmt.Sprintf("%s <- %s", fwd.LocalAddr, fwd.RemoteAddr))
		}

		if len(results) == 0 {
			return carapace.ActionMessage("no Wireguard port forwarders")
		}

		return carapace.ActionValuesDescribed(results...).Tag("wireguard port forwarders")
	}

	return carapace.ActionCallback(callback)
}
