package transport


import (
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
)

func grpcKeepaliveOptions() []grpc.ServerOption {
	if serverConfig == nil || serverConfig.GRPC == nil || serverConfig.GRPC.Keepalive == nil {
		return nil
	}

	minTimeSeconds := serverConfig.GRPC.Keepalive.MinTimeSeconds
	if minTimeSeconds <= 0 {
		return nil
	}

	permitWithoutStream := true
	if serverConfig.GRPC.Keepalive.PermitWithoutStream != nil {
		permitWithoutStream = *serverConfig.GRPC.Keepalive.PermitWithoutStream
	}

	policy := keepalive.EnforcementPolicy{
		MinTime:             time.Duration(minTimeSeconds) * time.Second,
		PermitWithoutStream: permitWithoutStream,
	}
	return []grpc.ServerOption{
		grpc.KeepaliveEnforcementPolicy(policy),
	}
}
