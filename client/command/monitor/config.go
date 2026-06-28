package monitor


import (
	"context"

	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/forms"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
)

func MonitorConfigCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {

	resp, err := con.Rpc.MonitorListConfig(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	PrintWTConfig(resp, con)
}

func MonitorAddConfigCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {

	apiKey, _ := cmd.Flags().GetString("apiKey")
	apiPassword, _ := cmd.Flags().GetString("apiPassword")
	apiType, _ := cmd.Flags().GetString("type")

	MonitoringProvider := &clientpb.MonitoringProvider{Type: apiType, APIKey: apiKey}

	if apiType == "xforce" {
		MonitoringProvider.APIPassword = apiPassword
	}

	resp, err := con.Rpc.MonitorAddConfig(context.Background(), MonitoringProvider)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	if resp != nil && resp.Err != "" {
		con.PrintErrorf("%s\n", resp.Err)
		return
	}
	con.PrintInfof("Added monitoring configuration\n")
}

func MonitorDelConfigCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {

	resp, err := con.Rpc.MonitorListConfig(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}

	config, err := selectWatchtowerConfig(resp)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}

	_, err = con.Rpc.MonitorDelConfig(context.Background(), config)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	con.PrintInfof("Removed monitoring configuration\n")
}

func PrintWTConfig(configs *clientpb.MonitoringProviders, con *console.PhantomClient) {
	tw := table.NewWriter()
	tw.SetStyle(settings.GetTableStyle(con))

	tw.AppendHeader(table.Row{
		"ID",
		"Type",
		"APIKey",
		"APIPassword",
	})

	for _, config := range configs.Providers {
		row := table.Row{}
		row = append(row, config.ID)
		row = append(row, config.Type)
		row = append(row, config.APIKey)
		row = append(row, config.APIPassword)
		tw.AppendRow(row)
	}

	con.Printf("%s\n", tw.Render())
}

func selectWatchtowerConfig(configs *clientpb.MonitoringProviders) (*clientpb.MonitoringProvider, error) {

	var options []string
	for _, config := range configs.Providers {
		options = append(options, config.Type)
	}

	selected := ""
	err := forms.Select("Select a configuration:", options, &selected)
	if err != nil {
		return nil, err
	}

	for _, provider := range configs.Providers {
		if provider.Type == selected {
			return provider, nil
		}
	}
	return nil, nil
}
