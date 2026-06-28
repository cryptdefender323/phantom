package rpc


import (
	"context"

	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

func (rpc *Server) RegistryRead(ctx context.Context, req *phantompb.RegistryReadReq) (*phantompb.RegistryRead, error) {
	resp := &phantompb.RegistryRead{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) RegistryWrite(ctx context.Context, req *phantompb.RegistryWriteReq) (*phantompb.RegistryWrite, error) {
	resp := &phantompb.RegistryWrite{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) RegistryCreateKey(ctx context.Context, req *phantompb.RegistryCreateKeyReq) (*phantompb.RegistryCreateKey, error) {
	resp := &phantompb.RegistryCreateKey{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) RegistryDeleteKey(ctx context.Context, req *phantompb.RegistryDeleteKeyReq) (*phantompb.RegistryDeleteKey, error) {
	resp := &phantompb.RegistryDeleteKey{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) RegistryListSubKeys(ctx context.Context, req *phantompb.RegistrySubKeyListReq) (*phantompb.RegistrySubKeyList, error) {
	resp := &phantompb.RegistrySubKeyList{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) RegistryListValues(ctx context.Context, req *phantompb.RegistryListValuesReq) (*phantompb.RegistryValuesList, error) {
	resp := &phantompb.RegistryValuesList{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) RegistryReadHive(ctx context.Context, req *phantompb.RegistryReadHiveReq) (*phantompb.RegistryReadHive, error) {
	resp := &phantompb.RegistryReadHive{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(req, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
