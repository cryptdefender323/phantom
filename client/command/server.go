package command


import (
	"fmt"
	"os"

	"github.com/cryptdefender3232/phantom/client/command/ai"
	"github.com/cryptdefender3232/phantom/client/command/aka"
	"github.com/cryptdefender3232/phantom/client/command/alias"
	"github.com/cryptdefender3232/phantom/client/command/armory"
	"github.com/cryptdefender3232/phantom/client/command/beacons"
	"github.com/cryptdefender3232/phantom/client/command/builders"
	"github.com/cryptdefender3232/phantom/client/command/c2profiles"
	"github.com/cryptdefender3232/phantom/client/command/certificates"
	"github.com/cryptdefender3232/phantom/client/command/clean"
	"github.com/cryptdefender3232/phantom/client/command/crack"
	"github.com/cryptdefender3232/phantom/client/command/creds"
	docscmd "github.com/cryptdefender3232/phantom/client/command/docs"
	"github.com/cryptdefender3232/phantom/client/command/exit"
	"github.com/cryptdefender3232/phantom/client/command/extensions"
	"github.com/cryptdefender3232/phantom/client/command/generate"
	"github.com/cryptdefender3232/phantom/client/command/hosts"
	"github.com/cryptdefender3232/phantom/client/command/info"
	"github.com/cryptdefender3232/phantom/client/command/jobs"
	"github.com/cryptdefender3232/phantom/client/command/licenses"
	"github.com/cryptdefender3232/phantom/client/command/loot"
	"github.com/cryptdefender3232/phantom/client/command/mcp"
	"github.com/cryptdefender3232/phantom/client/command/monitor"
	"github.com/cryptdefender3232/phantom/client/command/operators"
	"github.com/cryptdefender3232/phantom/client/command/reaction"
	"github.com/cryptdefender3232/phantom/client/command/serverctx"
	"github.com/cryptdefender3232/phantom/client/command/audit"
	"github.com/cryptdefender3232/phantom/client/command/engagements"
	"github.com/cryptdefender3232/phantom/client/command/sessions"
	"github.com/cryptdefender3232/phantom/client/command/settings"
	shellcodeencoders "github.com/cryptdefender3232/phantom/client/command/shellcode-encoders"
	sgn "github.com/cryptdefender3232/phantom/client/command/shikata-ga-nai"
	"github.com/cryptdefender3232/phantom/client/command/socks"
	"github.com/cryptdefender3232/phantom/client/command/taskmany"
	"github.com/cryptdefender3232/phantom/client/command/update"
	"github.com/cryptdefender3232/phantom/client/command/use"
	"github.com/cryptdefender3232/phantom/client/command/websites"
	"github.com/cryptdefender3232/phantom/client/command/wireguard"
	client "github.com/cryptdefender3232/phantom/client/console"
	consts "github.com/cryptdefender3232/phantom/client/constants"
	"github.com/reeflective/console"
	"github.com/spf13/cobra"
)

func ServerCommands(con *client.PhantomClient, serverCmds func() []*cobra.Command) console.Commands {
	serverCommands := func() *cobra.Command {
		server := &cobra.Command{
			Short: "Server commands",
			CompletionOptions: cobra.CompletionOptions{
				HiddenDefaultCmd: true,
			},
		}
		if !con.IsCLI {
			server.SilenceErrors = true
			server.SilenceUsage = true
		}

		bind := makeBind(server, con)

		if serverCmds != nil {
			server.AddGroup(&cobra.Group{ID: consts.MultiplayerHelpGroup, Title: consts.MultiplayerHelpGroup})
			server.AddCommand(serverCmds()...)
		}



		bind(consts.GenericHelpGroup,
			exit.Command,
			ai.ServerCommands,
			docscmd.ServerCommands,
			serverctx.Commands,
			licenses.Commands,
			settings.Commands,
			alias.Commands,
			extensions.Commands,
			armory.Commands,
			update.Commands,
			operators.Commands,
			creds.Commands,
			crack.Commands,
			certificates.Commands,
			clean.Command,
			aka.ServerCommands,
			audit.Commands,
			engagements.Commands,
		)

		bind(consts.NetworkHelpGroup,
			jobs.Commands,
			mcp.Commands,
			websites.Commands,
			wireguard.Commands,
			c2profiles.Commands,
			socks.RootCommands,
		)

		bind(consts.PayloadsHelpGroup,
			sgn.Commands,
			shellcodeencoders.Commands,
			generate.Commands,
			builders.Commands,
		)

		bind(consts.PhantomHelpGroup,
			use.Commands,
			info.Commands,
			sessions.Commands,
			beacons.Commands,
			monitor.Commands,
			loot.Commands,
			hosts.Commands,
			reaction.Commands,
			taskmany.Command,
		)


		extensionManifests := extensions.GetAllExtensionManifests()
		for _, manifest := range extensionManifests {
			_, err := extensions.LoadExtensionManifest(manifest)
			if err != nil {
				fmt.Printf("Failed to load extension: %s\n", err)
				continue
			}

		}


		if !con.IsCLI {
			n, err := reaction.LoadReactions()
			if err != nil && !os.IsNotExist(err) {
				con.PrintErrorf("Failed to load reactions: %s\n", err)
			} else if n > 0 {
				con.PrintInfof("Loaded %d reaction(s) from disk\n", n)
			}
		}

		server.InitDefaultHelpCmd()
		server.SetHelpCommandGroupID(consts.GenericHelpGroup)

		return server
	}

	return serverCommands
}
