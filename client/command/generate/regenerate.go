package generate


import (
	"context"
	"os"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/spf13/cobra"
)

func RegenerateCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	save, _ := cmd.Flags().GetString("save")
	if save == "" {
		save, _ = os.Getwd()
	}

	var name string
	if len(args) > 0 {
		name = args[0]
	}

	regenerate, err := con.Rpc.Regenerate(context.Background(), &clientpb.RegenerateReq{
		ImplantName: name,
	})
	if err != nil {
		con.PrintErrorf("Failed to regenerate implant %s\n", err)
		return
	}
	if regenerate.File == nil {
		con.PrintErrorf("Failed to regenerate implant (no data)\n")
		return
	}
	saveTo, err := saveLocation(save, regenerate.File.Name, con)
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}
	err = os.WriteFile(saveTo, regenerate.File.Data, 0o700)
	if err != nil {
		con.PrintErrorf("Failed to write to %s\n", err)
		return
	}
	con.PrintInfof("Implant binary saved to: %s\n", saveTo)
}
