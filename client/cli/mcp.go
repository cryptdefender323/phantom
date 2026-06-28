package cli


import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/cryptdefender3232/phantom/client/assets"
	"github.com/cryptdefender3232/phantom/client/console"
	clientmcp "github.com/cryptdefender3232/phantom/client/mcp"
	"github.com/cryptdefender3232/phantom/client/transport"
	"github.com/spf13/cobra"
)

func mcpCmd(con *console.PhantomClient) *cobra.Command {
	mcpCmd := &cobra.Command{
		Use:   "mcp",
		Short: "Start the MCP stdio server",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runMCP(cmd, con)
		},
	}
	mcpCmd.Flags().String("config", "", "path to client config file")
	return mcpCmd
}

func runMCP(cmd *cobra.Command, con *console.PhantomClient) error {
	if err := applyMultiplayerConnectMode(cmd); err != nil {
		return err
	}

	configPath, _ := cmd.Flags().GetString("config")
	config, err := loadMCPClientConfig(configPath)
	if err != nil {
		fmt.Printf("%s\n", err)
		return nil
	}

	rpc, ln, err := transport.MTLSConnect(config)
	if err != nil {
		fmt.Printf("Connection to server failed %s\n", err)
		return nil
	}
	defer transport.CloseGRPCConnection(ln)

	con.Rpc = rpc
	go handleConnectionLost(ln)

	cfg := clientmcp.DefaultConfig()
	if err := clientmcp.ServeStdio(cfg, con.Rpc); err != nil {
		fmt.Printf("MCP server error: %s\n", err)
		return nil
	}
	return nil
}

func loadMCPClientConfig(path string) (*assets.ClientConfig, error) {
	if path != "" {
		configPath := path
		if !filepath.IsAbs(configPath) {
			if _, err := os.Stat(configPath); err != nil {
				configPath = filepath.Join(assets.GetConfigDir(), configPath)
			}
		}
		return assets.ReadConfig(configPath)
	}

	configs := assets.GetConfigs()
	switch len(configs) {
	case 0:
		return nil, fmt.Errorf("no config files found at %s (use --config)", assets.GetConfigDir())
	case 1:
		for _, config := range configs {
			return config, nil
		}
	default:
		return nil, fmt.Errorf("multiple configs found; use --config to select one")
	}
	return nil, fmt.Errorf("no config files found")
}
