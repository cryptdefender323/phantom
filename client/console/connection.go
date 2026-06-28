package console

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/cryptdefender3232/phantom/client/assets"
	"github.com/cryptdefender3232/phantom/client/core"
	"github.com/cryptdefender3232/phantom/client/transport"
	"github.com/cryptdefender3232/phantom/protobuf/rpcpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
)

// In the phantom-client binary this is typically sourced from ~/.phantom-client/configs
