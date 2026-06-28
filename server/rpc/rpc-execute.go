package rpc


import (
	"context"

	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

func (rpc *Server) Execute(ctx context.Context, req *phantompb.ExecuteReq) (*phantompb.Execute, error) {
	resp := &phantompb.Execute{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) ExecuteWindows(ctx context.Context, req *phantompb.ExecuteWindowsReq) (*phantompb.Execute, error) {
	resp := &phantompb.Execute{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
