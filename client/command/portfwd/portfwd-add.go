package portfwd


import (
	"fmt"
	"log"
	"net"
	"regexp"
	"time"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/core"
	"github.com/cryptdefender3232/phantom/client/tcpproxy"
	"github.com/spf13/cobra"
)

var portNumberOnlyRegexp = regexp.MustCompile("^[0-9]+$")

func PortfwdAddCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	session := con.ActiveTarget.GetSessionInteractive()
	if session == nil {
		return
	}
	if session.GetActiveC2() == "dns" {
		con.PrintWarnf("The current C2 is DNS, this is going to be a very slow tunnel!\n")
	}
	if session.Transport == "wg" {
		con.PrintWarnf("The current C2 is WireGuard, we recommend using the `wg-portfwd` command!\n")
	}
	remoteAddr, _ := cmd.Flags().GetString("remote")
	if remoteAddr == "" {
		con.PrintErrorf("Must specify a remote target host:port\n")
		return
	}
	remoteHost, remotePort, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		con.PrintErrorf("Failed to parse remote target %s\n", err)
		return
	}
	if remotePort == "3389" {
		con.PrintWarnf("RDP is generally broken over tunneled portfwds, we recommend using WireGuard portfwds\n")
	}
	bindAddr, _ := cmd.Flags().GetString("bind")
	if bindAddr == "" {
		con.PrintErrorf("Must specify a bind target host:port (e.g. 127.0.0.1:8000)")
		return
	}
	if portNumberOnlyRegexp.MatchString(bindAddr) {
		bindAddr = fmt.Sprintf("127.0.0.1:%s", bindAddr)
	}

	keepAlive, _ := cmd.Flags().GetInt32("keepalive")
	var keepAlivePeriod time.Duration
	if keepAlive > 0 {
		keepAlivePeriod = time.Duration(keepAlive) * time.Second
	} else if keepAlive < 0 {
		keepAlivePeriod = -1 * time.Second
	} else {
		keepAlivePeriod = 30 * time.Second
	}

	tcpProxy := &tcpproxy.Proxy{}
	channelProxy := &core.ChannelProxy{
		Rpc:             con.Rpc,
		Session:         session,
		RemoteAddr:      remoteAddr,
		BindAddr:        bindAddr,
		KeepAlivePeriod: keepAlivePeriod,
		DialTimeout:     30 * time.Second,
	}
	tcpProxy.AddRoute(bindAddr, channelProxy)
	core.Portfwds.Add(tcpProxy, channelProxy)

	go func() {
		err := tcpProxy.Run()
		if err != nil {
			log.Printf("Proxy error %s", err)
		}
	}()

	con.PrintInfof("Port forwarding %s -> %s:%s\n", bindAddr, remoteHost, remotePort)
}
