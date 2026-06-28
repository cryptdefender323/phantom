package rpc


import (
	"context"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/server/core"
)

func (rpc *Server) PivotGraph(ctx context.Context, req *commonpb.Empty) (*clientpb.PivotGraph, error) {
	pivotGraph := &clientpb.PivotGraph{
		Children: []*clientpb.PivotGraphEntry{},
	}
	for _, topLevel := range core.PivotGraph() {
		pivotGraph.Children = append(pivotGraph.Children, topLevel.ToProtobuf())
	}
	return pivotGraph, nil
}

func (rpc *Server) PivotSessionListeners(ctx context.Context, req *phantompb.PivotListenersReq) (*phantompb.PivotListeners, error) {
	resp := &phantompb.PivotListeners{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) PivotStartListener(ctx context.Context, req *phantompb.PivotStartListenerReq) (*phantompb.PivotListener, error) {
	resp := &phantompb.PivotListener{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) PivotStopListener(ctx context.Context, req *phantompb.PivotStopListenerReq) (*commonpb.Empty, error) {
	resp := &phantompb.PivotListener{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return &commonpb.Empty{}, nil
}
