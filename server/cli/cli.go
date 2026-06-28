package cli


import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/spf13/cobra"

	clientcli "github.com/cryptdefender3232/phantom/client/cli"
	"github.com/cryptdefender3232/phantom/server/assets"
	"github.com/cryptdefender3232/phantom/server/c2"
	"github.com/cryptdefender3232/phantom/server/certs"
	"github.com/cryptdefender3232/phantom/server/configs"
	"github.com/cryptdefender3232/phantom/server/console"
	"github.com/cryptdefender3232/phantom/server/cryptography"
	"github.com/cryptdefender3232/phantom/server/daemon"
	"github.com/cryptdefender3232/phantom/server/db"
)

const (

	forceFlagStr = "force"

	nameFlagStr        = "name"
	lhostFlagStr       = "lhost"
	lportFlagStr       = "lport"
	saveFlagStr        = "save"
	outputFlagStr      = "output"
	permissionsFlagStr = "permissions"
	tailscaleFlagStr   = "tailscale"
	enableWGFlagStr    = "enable-wg"

	caTypeFlagStr = "type"
	loadFlagStr   = "load"

	logFileName = "console.log"
)

func initConsoleLogging(appDir string) *os.File {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	logFile, err := os.OpenFile(filepath.Join(appDir, "logs", logFileName), os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		log.Fatalf("Error opening file: %v", err)
	}
	log.SetOutput(logFile)
	return logFile
}

func init() {
	rootCmd.Flags().String(clientcli.RCFlagName, "", "path to rc script file")

	unpackCmd.Flags().BoolP(forceFlagStr, "f", false, "Force unpack and overwrite")
	rootCmd.AddCommand(unpackCmd)

	operatorCmd.Flags().StringP(nameFlagStr, "n", "", "operator name")
	operatorCmd.Flags().StringP(lhostFlagStr, "l", "", "multiplayer listener host")
	operatorCmd.Flags().Uint16P(lportFlagStr, "p", uint16(31337), "multiplayer listener port")
	operatorCmd.Flags().StringP(saveFlagStr, "s", "", "save file to ...")
	operatorCmd.Flags().StringP(outputFlagStr, "o", "file", "output format (file, stdout)")
	operatorCmd.Flags().StringSliceP(permissionsFlagStr, "P", []string{}, "grant permissions to the operator profile (all, builder, crackstation)")
	operatorCmd.Flags().Bool(enableWGFlagStr, false, "include WireGuard tunnel settings in the generated operator config")
	rootCmd.AddCommand(operatorCmd)

	cmdExportCA.Flags().StringP(saveFlagStr, "s", "", "save CA to file ...")
	cmdExportCA.Flags().StringP(caTypeFlagStr, "t", "", fmt.Sprintf("ca type (%s)", strings.Join(validCATypes(), ", ")))
	rootCmd.AddCommand(cmdExportCA)

	cmdImportCA.Flags().StringP(loadFlagStr, "l", "", "load CA from file ...")
	cmdImportCA.Flags().StringP(caTypeFlagStr, "t", "", fmt.Sprintf("ca type (%s)", strings.Join(validCATypes(), ", ")))
	rootCmd.AddCommand(cmdImportCA)

	daemonCmd.Flags().StringP(lhostFlagStr, "l", daemon.BlankHost, "multiplayer listener host")
	daemonCmd.Flags().Uint16P(lportFlagStr, "p", daemon.BlankPort, "multiplayer listener port")
	daemonCmd.Flags().BoolP(forceFlagStr, "f", false, "force unpack and overwrite static assets")
	daemonCmd.Flags().BoolP(tailscaleFlagStr, "t", false, "enable tailscale")
	daemonCmd.Flags().Bool(enableWGFlagStr, false, "wrap the multiplayer listener in WireGuard")
	rootCmd.AddCommand(daemonCmd)

	rootCmd.AddCommand(initBuilderCmd())

	rootCmd.AddCommand(versionCmd)
}

var rootCmd = &cobra.Command{
	Use:   "phantom-server",
	Short: "",
	Long:  ``,
	Run: func(cmd *cobra.Command, args []string) {

		appDir := assets.GetRootAppDir()
		logFile := initConsoleLogging(appDir)
		defer logFile.Close()

		defer func() {
			if r := recover(); r != nil {
				log.Printf("panic:\n%s", debug.Stack())
				fmt.Println("stacktrace from panic: \n" + string(debug.Stack()))
				os.Exit(99)
			}
		}()

		assets.Setup(false, true)
		certs.SetupCAs()
		certs.SetupWGKeys()
		certs.SetupMultiplayerWGKeys()
		cryptography.AgeServerKeyPair()
		cryptography.MinisignServerPrivateKey()
		c2.SetupDefaultC2Profiles()
		_, _ = configs.LoadCrackConfig()

		serverConfig := configs.GetServerConfig()
		listenerJobs, err := db.ListenerJobs()
		if err != nil {
			fmt.Printf("[!] Failed to load persistent listener jobs: %s\n", err)
		}

		err = StartPersistentJobs(listenerJobs)
		if err != nil {
			fmt.Printf("[!] %s\n", err)
		}
		if serverConfig.DaemonMode {
			daemon.Start(daemon.BlankHost, daemon.BlankPort, serverConfig.DaemonConfig.Tailscale, serverConfig.DaemonConfig.WireGuardEnabled())
		} else {
			rcScript, err := clientcli.ReadRCScript(cmd)
			if err != nil {
				fmt.Printf("Failed to read rc script: %s\n", err)
				return
			}

			os.Args = os.Args[:1]
			console.Start(rcScript)
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
