package cli


import (
	"fmt"
	"log"
	"os"
	"path"

	"github.com/cryptdefender3232/phantom/client/assets"
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/rsteube/carapace"
	"github.com/spf13/cobra"
)

const (
	logFileName = "phantom-client.log"
)

func initLogging(appDir string) *os.File {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	logFile, err := os.OpenFile(path.Join(appDir, logFileName), os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		panic(fmt.Sprintf("[!] Error opening file: %s", err))
	}
	log.SetOutput(logFile)
	return logFile
}

func init() {
	appDir := assets.GetRootAppDir()
	logFile := initLogging(appDir)
	defer logFile.Close()

	rootCmd.TraverseChildren = true
	rootCmd.Flags().String(RCFlagName, "", "path to rc script file")
	rootCmd.PersistentFlags().Bool(enableWGFlag, false, "connect to multiplayer through the operator config's WireGuard wrapper")

	con := console.NewConsole(false)

	rootCmd.AddCommand(importCmd())

	rootCmd.AddCommand(cmdVersion)

	rootCmd.AddCommand(consoleCmd(con))

	rootCmd.AddCommand(mcpCmd(con))

	rootCmd.AddCommand(implantCmd(con))

	rootCmd.RunE, rootCmd.PostRunE = consoleRunnerCmd(con, true)

	carapace.Gen(rootCmd)
}

var rootCmd = &cobra.Command{
	Use:   "phantom-client",
	Short: "",
	Long:  ``,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Printf("root command: %s\n", err)
		os.Exit(1)
	}
}
