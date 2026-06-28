package rpc


import (
	"context"

	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/server/core"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

var (
	ErrTunnelInitFailure = status.Error(codes.Internal, "Failed to initialize tunnel")
)

func (rpc *Server) Shell(ctx context.Context, req *phantompb.ShellReq) (*phantompb.Shell, error) {
	if req == nil || req.Request == nil {
		return nil, ErrMissingRequestField
	}

	session := core.Sessions.Get(req.Request.SessionID)
	if session == nil {
		return nil, ErrInvalidSessionID
	}
	tunnel := core.Tunnels.Get(req.TunnelID)
	if tunnel == nil {
		return nil, rpcError(core.ErrInvalidTunnelID)
	}
	reqData, err := proto.Marshal(req)
	if err != nil {
		return nil, rpcError(err)
	}
	data, err := session.Request(phantompb.MsgNumber(req), rpc.getTimeout(req), reqData)
	if err != nil {
		return nil, rpcError(err)
	}
	shell := &phantompb.Shell{}
	err = proto.Unmarshal(data, shell)
	if err != nil {
		return nil, rpcError(err)
	}
	return shell, nil
}

func (rpc *Server) ShellResize(ctx context.Context, req *phantompb.ShellResizeReq) (*commonpb.Empty, error) {
	if req == nil || req.Request == nil {
		return nil, ErrMissingRequestField
	}

	session := core.Sessions.Get(req.Request.SessionID)
	if session == nil {
		return nil, ErrInvalidSessionID
	}
	if core.Tunnels.Get(req.TunnelID) == nil {
		return &commonpb.Empty{}, nil
	}
	reqData, err := proto.Marshal(req)
	if err != nil {
		return nil, rpcError(err)
	}
	_, err = session.Request(phantompb.MsgNumber(req), rpc.getTimeout(req), reqData)
	if err != nil {
		return nil, rpcError(err)
	}
	return &commonpb.Empty{}, nil
}

func (rpc *Server) RunSSHCommand(ctx context.Context, req *phantompb.SSHCommandReq) (*phantompb.SSHCommand, error) {
	resp := &phantompb.SSHCommand{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
