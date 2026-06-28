package generate


import (
	"context"

	"github.com/spf13/cobra"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/client/forms"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
)

func ImplantsStageCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	builds, err := con.Rpc.ImplantBuilds(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("Unable to load implant builds '%s'\n", err)
		return
	}

	options := []string{}
	for name := range builds.Configs {
		options = append(options, name)
	}

	selected := []string{}
	_ = forms.MultiSelect("Select sessions and beacons to expose:", options, &selected)

	_, err = con.Rpc.StageImplantBuild(context.Background(), &clientpb.ImplantStageReq{Build: selected})
	if err != nil {
		con.PrintErrorf("Failed to serve implant %s\n", err)
		return
	}
}
