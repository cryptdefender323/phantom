package cursed


import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/cryptdefender3232/phantom/client/command/settings"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/core"
	"github.com/cryptdefender3232/phantom/client/forms"
	"github.com/cryptdefender3232/phantom/util"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
)

func CursedCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	cursedProcesses := [][]string{}
	core.CursedProcesses.Range(func(key, value interface{}) bool {
		curse := value.(*core.CursedProcess)
		cursedProcesses = append(cursedProcesses, []string{
			fmt.Sprintf("%d", curse.BindTCPPort),
			strings.Split(curse.SessionID, "-")[0],
			fmt.Sprintf("%d", curse.PID),
			curse.Platform,
			curse.ExePath,
			curse.DebugURL().String(),
		})
		return true
	})
	if 0 < len(cursedProcesses) {
		tw := table.NewWriter()
		tw.SetStyle(settings.GetTableStyle(con))
		tw.AppendHeader(table.Row{
			"Bind Port", "Session ID", "PID", "Platform", "Executable", "Debug URL",
		})
		for _, rowEntries := range cursedProcesses {
			row := table.Row{}
			for _, entry := range rowEntries {
				row = append(row, entry)
			}
			tw.AppendRow(table.Row(row))
		}
		con.Printf("%s\n", tw.Render())
	} else {
		con.PrintInfof("No cursed processes\n")
	}
}

func selectCursedProcess(con *console.PhantomClient) *core.CursedProcess {
	cursedProcesses := []*core.CursedProcess{}
	core.CursedProcesses.Range(func(key, value interface{}) bool {
		cursedProcesses = append(cursedProcesses, value.(*core.CursedProcess))
		return true
	})
	if len(cursedProcesses) < 1 {
		con.PrintErrorf("No cursed processes\n")
		return nil
	}

	port2process := map[int]*core.CursedProcess{}
	outputBuf := bytes.NewBufferString("")
	table := tabwriter.NewWriter(outputBuf, 0, 2, 2, ' ', 0)
	for _, cursedProcess := range cursedProcesses {
		fmt.Fprintf(table, "%d\t%s\t%s\n",
			cursedProcess.BindTCPPort,
			fmt.Sprintf("[Session %s]", strings.Split(cursedProcess.SessionID, "-")[0]),
			cursedProcess.ExePath)
		port2process[cursedProcess.BindTCPPort] = cursedProcess
	}
	table.Flush()
	options := strings.Split(outputBuf.String(), "\n")
	options = options[:len(options)-1]
	selected := ""
	err := forms.Select("Select a curse:", options, &selected)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return nil
	}
	if selected == "" {
		return nil
	}
	selectedPortNumber, _ := strconv.Atoi(strings.Split(selected, " ")[0])
	return port2process[selectedPortNumber]
}

func getRemoteDebuggerPort(cmd *cobra.Command) int {
	port, _ := cmd.Flags().GetInt("remote-debugging-port")
	if port == 0 {
		port = util.Intn(30000) + 10000
	}
	return port
}
