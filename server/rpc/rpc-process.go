package rpc


import (
	"context"

	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

func (rpc *Server) Ps(ctx context.Context, req *phantompb.PsReq) (*phantompb.Ps, error) {
	resp := &phantompb.Ps{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) ProcessDump(ctx context.Context, req *phantompb.ProcessDumpReq) (*phantompb.ProcessDump, error) {
	resp := &phantompb.ProcessDump{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) Terminate(ctx context.Context, req *phantompb.TerminateReq) (*phantompb.Terminate, error) {
	resp := &phantompb.Terminate{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
