package generate


import (
	"os"
	"strings"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/spf13/cobra"
)

func ProfilesGenerateCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	var name string
	if len(args) > 0 {
		name = args[0]
	}

	if name == "" {
		con.PrintErrorf("No profile name specified\n")
		return
	}

	implantName, _ := cmd.Flags().GetString("name")
	save, _ := cmd.Flags().GetString("save")
	if save == "" {
		save, _ = os.Getwd()
	}
	profile := GetImplantProfileByName(name, con)
	if profile != nil {
		if cmd.Flags().Changed("shellcode-encoder") {
			rawEncoder, _ := cmd.Flags().GetString("shellcode-encoder")
			rawEncoder = strings.TrimSpace(rawEncoder)
			if rawEncoder == "" {
				con.PrintErrorf("shellcode-encoder cannot be empty; use 'none' to disable encoding\n")
				return
			}

			normalized := normalizeShellcodeEncoderName(rawEncoder)
			if normalized == "none" {
				profile.Config.ShellcodeEncoder = clientpb.ShellcodeEncoder_NONE
				profile.Config.SGNEnabled = false
			} else if profile.Config.Format != clientpb.OutputFormat_SHELLCODE {
				con.PrintWarnf("Shellcode encoder only applies when using `--format shellcode`, ignoring.\n")
			} else {
				encoderMap, err := fetchShellcodeEncoderMap(con)
				if err != nil {
					con.PrintErrorf("Failed to fetch shellcode encoders: %s\n", err)
					return
				}
				encoder, ok := shellcodeEncoderEnumForArch(encoderMap, profile.Config.GOARCH, rawEncoder)
				if !ok {
					compatible := compatibleShellcodeEncoderNames(encoderMap, profile.Config.GOARCH)
					if len(compatible) == 0 {
						con.PrintErrorf("No shellcode encoders are available for arch %s\n", normalizeShellcodeArch(profile.Config.GOARCH))
					} else {
						con.PrintErrorf("Unsupported shellcode encoder %q for arch %s (valid: %s)\n", rawEncoder, normalizeShellcodeArch(profile.Config.GOARCH), strings.Join(compatible, ", "))
					}
					return
				}
				profile.Config.ShellcodeEncoder = encoder
				profile.Config.SGNEnabled = encoder == clientpb.ShellcodeEncoder_SHIKATA_GA_NAI
			}
		}
		_, err := compile(implantName, profile.Config, nil, save, con)
		if err != nil {
			return
		}
	} else {
		con.PrintErrorf("No profile with name '%s'", name)
	}
}
