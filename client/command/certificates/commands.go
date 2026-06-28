package certificates


import (
	"github.com/cryptdefender3232/phantom/client/command/flags"
	"github.com/cryptdefender3232/phantom/client/command/help"
	"github.com/cryptdefender3232/phantom/client/console"
	consts "github.com/cryptdefender3232/phantom/client/constants"
	"github.com/rsteube/carapace"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func Commands(con *console.PhantomClient) []*cobra.Command {
	certificatesCmd := &cobra.Command{
		Use:   consts.CertificatesStr,
		Short: "Certificate management",
		Long:  help.GetHelpFor([]string{consts.CertificatesStr}),
		Run: func(cmd *cobra.Command, args []string) {
			CertificateInfoCmd(cmd, con, args)
		},
		GroupID: consts.GenericHelpGroup,
	}
	flags.Bind(consts.CertificatesStr, false, certificatesCmd, func(f *pflag.FlagSet) {
		f.BoolP("mtls", "m", false, "Show MTLS certificates")
		f.BoolP("https", "p", false, "Show HTTPS certificates")
		f.BoolP("implant", "i", false, "Show implant certificates")
		f.BoolP("server", "s", false, "Show server certificates")
		f.StringP("cn", "c", "", "Show certificate information for a provided common name")
	})
	flags.BindFlagCompletions(certificatesCmd, func(comp *carapace.ActionMap) {
		(*comp)["cn"] = CertificateCommonNameCompleter(con)
	})
	registerCertificateCNFlagCompletion(certificatesCmd, "cn", con)

	authoritiesCmd := &cobra.Command{
		Use:   "authorities",
		Short: "List certificate authorities",
		Run: func(cmd *cobra.Command, args []string) {
			CertificateAuthoritiesCmd(cmd, con, args)
		},
	}
	certificatesCmd.AddCommand(authoritiesCmd)

	return []*cobra.Command{
		certificatesCmd,
	}
}
