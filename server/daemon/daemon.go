package daemon


import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/cryptdefender3232/phantom/server/configs"
	"github.com/cryptdefender3232/phantom/server/log"
	"github.com/cryptdefender3232/phantom/server/transport"
)

var (
	serverConfig = configs.GetServerConfig()
	daemonLog    = log.NamedLogger("daemon", "main")

	BlankHost = "-"
	BlankPort = uint16(0)
)

func Start(host string, port uint16, tailscale bool, enableWG bool) {
	var (
		ln  net.Listener
		err error
	)
	if host == BlankHost {
		daemonLog.Info("No cli lhost, using config file or default value")
		host = serverConfig.DaemonConfig.Host
	}
	if port == BlankPort {
		daemonLog.Info("No cli lport, using config file or default value")
		port = uint16(serverConfig.DaemonConfig.Port)
	}

	daemonLog.Infof("Starting Phantom daemon %s:%d ...", host, port)
	if tailscale {
		_, ln, err = transport.StartTsNetClientListener(host, port)
	} else if enableWG {
		_, ln, err = transport.StartWGWrappedMtlsClientListener(host, port)
	} else {
		_, ln, err = transport.StartMtlsClientListener(host, port)
	}
	if err != nil {
		fmt.Printf("[!] Failed to start daemon %s\n", err)
		fmt.Printf("[*] If you previously run the multiplayer command, that automatically starts a listener which might conflict with the daemon execution (default port 31337)\n")
		fmt.Printf("[*] If you want to use the daemon mode kill the multiplayer job and try to start the daemon again.\n")
		daemonLog.Errorf("Error starting client listener %s", err)
		os.Exit(1)
	}

	done := make(chan bool)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM)
	go func() {
		<-signals
		daemonLog.Infof("Received SIGTERM, exiting ...")
		ln.Close()
		done <- true
	}()
	<-done
}
