package rportfwd


import (
	"context"
	"fmt"
	"regexp"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/spf13/cobra"
)

var portNumberOnlyRegexp = regexp.MustCompile("^[0-9]+$")

func StartRportFwdListenerCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session := con.ActiveTarget.GetSessionInteractive()
	if session == nil {
		return
	}
	if session.GetActiveC2() == "dns" {
		con.PrintWarnf("The current C2 is DNS, this is going to be a very slow tunnel!\n")
	}

	bindAddress, _ := cmd.Flags().GetString("bind")
	if portNumberOnlyRegexp.MatchString(bindAddress) {
		bindAddress = fmt.Sprintf(":%s", bindAddress)
	}

	forwardAddress, _ := cmd.Flags().GetString("remote")
	if portNumberOnlyRegexp.MatchString(forwardAddress) {
		forwardAddress = fmt.Sprintf("127.0.0.1:%s", forwardAddress)
	}
	keepAlive, _ := cmd.Flags().GetInt32("keepalive")

	rportfwdListener, err := con.Rpc.StartRportFwdListener(context.Background(), &phantompb.RportFwdStartListenerReq{
		Request:        con.ActiveTarget.Request(cmd),
		BindAddress:    bindAddress,
		ForwardAddress: forwardAddress,
		KeepAlive:      keepAlive,
	})
	if err != nil {
		con.PrintWarnf("%s\n", err)
		return
	}
	printStartedRportFwdListener(rportfwdListener, con)
}

func printStartedRportFwdListener(rportfwdListener *phantompb.RportFwdListener, con *console.PhantomClient) {
	if rportfwdListener.Response != nil && rportfwdListener.Response.Err != "" {
		con.PrintErrorf("%s", rportfwdListener.Response.Err)
		return
	}
	con.PrintInfof("Reverse port forwarding %s <- %s\n", rportfwdListener.ForwardAddress, rportfwdListener.BindAddress)
}
