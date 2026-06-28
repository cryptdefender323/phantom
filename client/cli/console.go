package cli


import (
	"fmt"
	"os"

	"github.com/cryptdefender3232/phantom/client/assets"
	"github.com/cryptdefender3232/phantom/client/command"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/transport"
	"github.com/cryptdefender3232/phantom/protobuf/rpcpb"
	"github.com/spf13/cobra"
	"google.golang.org/grpc"
)

func consoleCmd(con *console.PhantomClient) *cobra.Command {
	consoleCmd := &cobra.Command{
		Use:   "console",
		Short: "Start the phantom client console",
	}

	consoleCmd.Flags().String(RCFlagName, "", "path to rc script file")
	consoleCmd.RunE, consoleCmd.PersistentPostRunE = consoleRunnerCmd(con, true)
	return consoleCmd
}

func consoleRunnerCmd(con *console.PhantomClient, run bool) (pre, post func(cmd *cobra.Command, args []string) error) {
	pre = func(cmd *cobra.Command, _ []string) error {
		if err := applyMultiplayerConnectMode(cmd); err != nil {
			return err
		}

		configs := assets.GetConfigs()
		if len(configs) == 0 {
			fmt.Printf("No config files found at %s (see --help)\n", assets.GetConfigDir())
			return nil
		}
		configKey, config := selectConfig()
		if config == nil {
			return nil
		}

		rcScript, err := ReadRCScript(cmd)
		if err != nil {
			fmt.Printf("Failed to read rc script: %s\n", err)
			return nil
		}

		target := fmt.Sprintf("%s:%d", config.LHost, config.LPort)
		var rpc rpcpb.PhantomRPCClient
		var ln *grpc.ClientConn

		if run {
			rpc, ln, err = connectWithSpinner(os.Stdout, target, func(statusFn transport.ConnectStatusFn) (rpcpb.PhantomRPCClient, *grpc.ClientConn, error) {
				return transport.MTLSConnectWithStatus(config, statusFn)
			})
		} else {
			rpc, ln, err = transport.MTLSConnect(config)
		}
		if err != nil {
			fmt.Printf("Connection to server failed %s\n", err)
			return nil
		}
		return console.StartClient(con, rpc, ln, &console.ConnectionDetails{ConfigKey: configKey, Config: config}, command.ServerCommands(con, nil), command.PhantomCommands(con), run, rcScript)
	}

	post = func(_ *cobra.Command, _ []string) error {
		return con.CloseConnection()
	}

	return pre, post
}
