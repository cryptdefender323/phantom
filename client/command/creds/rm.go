package creds


import (
	"context"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/spf13/cobra"
)

func CredsRmCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	var id string
	if len(args) > 0 {
		id = args[0]
	}
	if id == "" {
		credential, err := SelectCredential(false, clientpb.HashType_INVALID, con)
		if err != nil {
			con.PrintErrorf("%s\n", err)
			return
		}
		id = credential.ID
	}
	_, err := con.Rpc.CredsRm(context.Background(), &clientpb.Credentials{
		Credentials: []*clientpb.Credential{
			{
				ID: id,
			},
		},
	})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	creds, err := con.Rpc.Creds(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	if len(creds.Credentials) == 0 {
		con.PrintInfof("No credentials 🙁\n")
		return
	}
	PrintCreds(creds.Credentials, con)
}
