package rpc


import (
	"context"

	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/server/core"
	"google.golang.org/protobuf/proto"
)

func (s *Server) Portfwd(ctx context.Context, req *phantompb.PortfwdReq) (*phantompb.Portfwd, error) {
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
	data, err := session.Request(phantompb.MsgNumber(req), s.getTimeout(req), reqData)
	if err != nil {
		return nil, rpcError(err)
	}
	portfwd := &phantompb.Portfwd{}
	err = proto.Unmarshal(data, portfwd)
	if err != nil {
		return nil, rpcError(err)
	}
	return portfwd, nil
}
