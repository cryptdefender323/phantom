package rpc


import (
	"context"

	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/server/core/rtunnels"
)

func (rpc *Server) GetRportFwdListeners(ctx context.Context, req *phantompb.RportFwdListenersReq) (*phantompb.RportFwdListeners, error) {
	resp := &phantompb.RportFwdListeners{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) StartRportFwdListener(ctx context.Context, req *phantompb.RportFwdStartListenerReq) (*phantompb.RportFwdListener, error) {
	if req == nil || req.Request == nil {
		return nil, ErrMissingRequestField
	}

	resp := &phantompb.RportFwdListener{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	if resp.Response.GetErr() == "" {
		addr := req.ForwardAddress
		if resp.ForwardAddress != "" {
			addr = resp.ForwardAddress
		}
		rtunnels.TrackListener(req.Request.SessionID, resp.ID, addr)
	}
	return resp, nil
}

func (rpc *Server) StopRportFwdListener(ctx context.Context, req *phantompb.RportFwdStopListenerReq) (*phantompb.RportFwdListener, error) {
	if req == nil || req.Request == nil {
		return nil, ErrMissingRequestField
	}

	resp := &phantompb.RportFwdListener{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	if resp.Response.GetErr() == "" {
		rtunnels.UntrackListener(req.Request.SessionID, req.ID)
	}
	return resp, nil
}
