package cli

import (
	"context"
	"fmt"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
)

func handleConnectionLost(ln *grpc.ClientConn) {
	if ln == nil {
		return
	}
	currentState := ln.GetState()
	if ln.WaitForStateChange(context.Background(), currentState) {
		newState := ln.GetState()
		if newState == connectivity.Idle {
			fmt.Println("\nLost connection to server. Exiting now.")
			os.Exit(1)
		}
	}
}
