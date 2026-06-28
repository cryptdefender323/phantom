package transport


import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/cryptdefender3232/phantom/protobuf/rpcpb"
	"github.com/cryptdefender3232/phantom/server/assets"
	"github.com/cryptdefender3232/phantom/server/log"
	"github.com/cryptdefender3232/phantom/server/rpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"tailscale.com/tsnet"
)

var (
	tsNetLog = log.NamedLogger("transport", "tsnet")
)

func StartTsNetClientListener(hostname string, port uint16) (*grpc.Server, net.Listener, error) {
	if hostname == "" {
		hostname = "phantom-server"
		machineName, _ := os.Hostname()
		if machineName != "" {
			hostname = fmt.Sprintf("%s-%s", hostname, machineName)
		}
	}

	tsNetLog.Infof("Starting gRPC/tsnet  listener on %s:%d", hostname, port)

	authKey := os.Getenv("TS_AUTHKEY")
	if authKey == "" {
		tsNetLog.Errorf("TS_AUTHKEY not set")
		return nil, nil, fmt.Errorf("TS_AUTHKEY not set")
	}

	tsnetDir := filepath.Join(assets.GetRootAppDir(), "tsnet")
	if err := os.MkdirAll(tsnetDir, 0700); err != nil {
		return nil, nil, err
	}

	tsNetServer := &tsnet.Server{
		Hostname: hostname,
		Dir:      tsnetDir,
		Logf:     tsNetLog.Debugf,
		AuthKey:  authKey,
	}
	ln, err := tsNetServer.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, nil, err
	}

	tlsConfig := getOperatorServerTLSConfig("multiplayer")
	creds := credentials.NewTLS(tlsConfig)
	options := []grpc.ServerOption{
		grpc.Creds(creds),
		grpc.MaxRecvMsgSize(ServerMaxMessageSize),
		grpc.MaxSendMsgSize(ServerMaxMessageSize),
	}
	options = append(options, grpcKeepaliveOptions()...)
	options = append(options, initMiddleware(true)...)
	grpcServer := grpc.NewServer(options...)
	rpcpb.RegisterPhantomRPCServer(grpcServer, rpc.NewServer())
	go func() {
		panicked := true
		defer func() {
			if panicked {
				tsNetLog.Errorf("stacktrace from panic: %s", string(debug.Stack()))
			}
		}()
		if err := grpcServer.Serve(ln); err != nil {
			tsNetLog.Warnf("gRPC/tsnet server exited with error: %v", err)
		} else {
			panicked = false
		}
	}()
	return grpcServer, ln, nil
}
