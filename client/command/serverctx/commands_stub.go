//go:build !client

package serverctx

import (
	"github.com/cryptdefender3232/phantom/client/console"
	"github.com/spf13/cobra"
)

func Commands(_ *console.PhantomClient) []*cobra.Command {
	return nil
}
