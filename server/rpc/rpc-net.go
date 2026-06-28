package rpc

import (
	"context"

	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
)


func (rpc *Server) Ifconfig(ctx context.Context, req *phantompb.IfconfigReq) (*phantompb.Ifconfig, error) {
	resp := &phantompb.Ifconfig{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) Netstat(ctx context.Context, req *phantompb.NetstatReq) (*phantompb.Netstat, error) {
	resp := &phantompb.Netstat{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
