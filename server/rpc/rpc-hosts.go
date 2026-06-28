package rpc


import (
	"context"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/server/db"
)


func (rpc *Server) Hosts(ctx context.Context, _ *commonpb.Empty) (*clientpb.AllHosts, error) {
	dbHosts, err := db.ListHosts()
	if err != nil {
		return nil, rpcError(err)
	}
	hosts := []*clientpb.Host{}
	for _, dbHost := range dbHosts {
		hosts = append(hosts, dbHost)
	}
	return &clientpb.AllHosts{Hosts: hosts}, nil
}

func (rpc *Server) Host(ctx context.Context, req *clientpb.Host) (*clientpb.Host, error) {
	dbHost, err := db.HostByHostUUID(req.HostUUID)
	if err != nil {
		return nil, rpcError(err)
	}
	return dbHost.ToProtobuf(), nil
}

func (rpc *Server) HostRm(ctx context.Context, req *clientpb.Host) (*commonpb.Empty, error) {
	dbHost, err := db.HostByHostUUID(req.HostUUID)
	if err != nil {
		return nil, rpcError(err)
	}
	err = db.Session().Delete(*dbHost).Error
	if err != nil {
		return nil, rpcError(err)
	}
	return &commonpb.Empty{}, nil
}

func (rpc *Server) HostIOCRm(ctx context.Context, req *clientpb.IOC) (*commonpb.Empty, error) {
	dbIOC, err := db.IOCByID(req.ID)
	if err != nil {
		return nil, rpcError(err)
	}
	err = db.Session().Delete(dbIOC).Error
	if err != nil {
		return nil, rpcError(err)
	}
	return &commonpb.Empty{}, nil
}
