package rpc


import (
	"context"

	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/server/log"
)

var (
	rpcWasmLog = log.NamedLogger("rpc", "wasm")
)

func (rpc *Server) RegisterWasmExtension(ctx context.Context, req *phantompb.RegisterWasmExtensionReq) (*phantompb.RegisterWasmExtension, error) {
	resp := &phantompb.RegisterWasmExtension{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) ListWasmExtensions(ctx context.Context, req *phantompb.ListWasmExtensionsReq) (*phantompb.ListWasmExtensions, error) {
	resp := &phantompb.ListWasmExtensions{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) ExecWasmExtension(ctx context.Context, req *phantompb.ExecWasmExtensionReq) (*phantompb.ExecWasmExtension, error) {
	resp := &phantompb.ExecWasmExtension{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
