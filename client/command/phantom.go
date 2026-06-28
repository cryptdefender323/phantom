package command


import (
	"fmt"

	"github.com/cryptdefender3232/phantom/client/assets"
	"github.com/cryptdefender3232/phantom/client/command/ai"
	"github.com/cryptdefender3232/phantom/client/command/aka"
	"github.com/cryptdefender3232/phantom/client/command/alias"
	"github.com/cryptdefender3232/phantom/client/command/backdoor"
	"github.com/cryptdefender3232/phantom/client/command/cursed"
	"github.com/cryptdefender3232/phantom/client/command/dllhijack"
	docscmd "github.com/cryptdefender3232/phantom/client/command/docs"
	"github.com/cryptdefender3232/phantom/client/command/edit"
	"github.com/cryptdefender3232/phantom/client/command/environment"
	"github.com/cryptdefender3232/phantom/client/command/exec"
	"github.com/cryptdefender3232/phantom/client/command/extensions"
	"github.com/cryptdefender3232/phantom/client/command/filesystem"
	"github.com/cryptdefender3232/phantom/client/command/hexedit"
	"github.com/cryptdefender3232/phantom/client/command/info"
	"github.com/cryptdefender3232/phantom/client/command/kill"
	"github.com/cryptdefender3232/phantom/client/command/network"
	"github.com/cryptdefender3232/phantom/client/command/pivots"
	"github.com/cryptdefender3232/phantom/client/command/portfwd"
	"github.com/cryptdefender3232/phantom/client/command/privilege"
	"github.com/cryptdefender3232/phantom/client/command/processes"
	"github.com/cryptdefender3232/phantom/client/command/reconfig"
	"github.com/cryptdefender3232/phantom/client/command/registry"
	"github.com/cryptdefender3232/phantom/client/command/rportfwd"
	"github.com/cryptdefender3232/phantom/client/command/screenshot"
	"github.com/cryptdefender3232/phantom/client/command/sessions"
	"github.com/cryptdefender3232/phantom/client/command/shell"
	"github.com/cryptdefender3232/phantom/client/command/socks"
	"github.com/cryptdefender3232/phantom/client/command/tasks"
	"github.com/cryptdefender3232/phantom/client/command/wasm"
	"github.com/cryptdefender3232/phantom/client/command/wireguard"
	client "github.com/cryptdefender3232/phantom/client/console"
	consts "github.com/cryptdefender3232/phantom/client/constants"
	"github.com/reeflective/console"
	"github.com/spf13/cobra"
)

func PhantomCommands(con *client.PhantomClient) console.Commands {
	phantomCommands := func() *cobra.Command {
		phantom := &cobra.Command{
			Short: "Implant commands",
			CompletionOptions: cobra.CompletionOptions{
				HiddenDefaultCmd: true,
			},
		}
		if !con.IsCLI {
			phantom.SilenceErrors = true
			phantom.SilenceUsage = true
		}

		bind := makeBind(phantom, con)

		bind(consts.PhantomCoreHelpGroup,
			ai.Commands,
			docscmd.Commands,
			reconfig.Commands,
			sessions.PhantomCommands,
			kill.Commands,
			tasks.Commands,
			pivots.Commands,
			aka.ImplantCommands,
		)

		bind(consts.InfoHelpGroup,
			info.PhantomCommands,
			screenshot.Commands,
			environment.Commands,
			registry.Commands,
			extensions.PhantomCommands,
		)

		bind(consts.FilesystemHelpGroup,
			edit.Commands,
			hexedit.Commands,
			filesystem.Commands,
		)

		bind(consts.NetworkHelpGroup,
			network.Commands,
			rportfwd.Commands,
			portfwd.Commands,
			socks.Commands,
			wireguard.PhantomCommands,
		)

		bind(consts.ExecutionHelpGroup,
			shell.Commands,
			exec.Commands,
			backdoor.Commands,
			dllhijack.Commands,
			cursed.Commands,
			wasm.Commands,
		)

		bind(consts.PrivilegesHelpGroup,
			privilege.Commands,
		)

		bind(consts.ProcessHelpGroup,
			processes.Commands,
		)

		bind(consts.AliasHelpGroup)

		bind(consts.ExtensionHelpGroup)


		aliasManifests := assets.GetInstalledAliasManifests()
		for _, manifest := range aliasManifests {
			_, err := alias.LoadAlias(manifest, phantom, con)
			if err != nil {
				con.PrintErrorf("Failed to load alias: %s", err)
				continue
			}
		}

		extensionManifests := extensions.GetAllExtensionManifests()
		for _, manifest := range extensionManifests {
			mext, err := extensions.LoadExtensionManifest(manifest)
			if err != nil {
				fmt.Printf("Failed to load extension: %s\n", err)
				continue
			}

			for _, ext := range mext.ExtCommand {
				extensions.ExtensionRegisterCommand(ext, phantom, con)
			}
		}



		phantom.InitDefaultHelpCmd()
		phantom.SetHelpCommandGroupID(consts.PhantomCoreHelpGroup)

		con.ExposeCommands()

		return phantom
	}

	return phantomCommands
}
