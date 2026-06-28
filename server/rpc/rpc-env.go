package rpc


import (
	"context"

	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

func (rpc *Server) GetEnv(ctx context.Context, req *phantompb.EnvReq) (*phantompb.EnvInfo, error) {
	resp := &phantompb.EnvInfo{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) SetEnv(ctx context.Context, req *phantompb.SetEnvReq) (*phantompb.SetEnv, error) {
	resp := &phantompb.SetEnv{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) UnsetEnv(ctx context.Context, req *phantompb.UnsetEnvReq) (*phantompb.UnsetEnv, error) {
	resp := &phantompb.UnsetEnv{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
