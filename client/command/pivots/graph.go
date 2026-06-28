package pivots


import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/spf13/cobra"
)

func PivotsGraphCmd(cmd *cobra.Command, con *console.PhantomClient, args []string) {
	graph, err := con.Rpc.PivotGraph(context.Background(), &commonpb.Empty{})
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}

	data, err := json.MarshalIndent(graph.Children, "", "  ")
	if err != nil {
		con.PrintErrorf("%s\n", err)
		return
	}

	fmt.Printf("%s\n", string(data))
}
