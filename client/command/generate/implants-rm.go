package generate

import (
	"context"
	"fmt"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/forms"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/spf13/cobra"
)

func ImplantsRmCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	name := args[0]
	if name == "" {
		con.PrintErrorf("No name specified\n")
		return
	}
	build := ImplantBuildByName(name, con)
	if build == nil {
		con.PrintErrorf("No implant build found with name '%s'\n", name)
		return
	}
	confirm := false
	_ = forms.Confirm(fmt.Sprintf("Remove '%s' build?", name), &confirm)
	if !confirm {
		return
	}
	_, err := con.Rpc.DeleteImplantBuild(context.Background(), &clientpb.DeleteReq{
		Name: name,
	})
	if err != nil {
		con.PrintErrorf("Failed to delete implant %s\n", err)
		return
	}
}
