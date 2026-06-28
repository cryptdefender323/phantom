package rpc


import (
	"context"
	"log"
	"os"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/server/configs"
	"github.com/cryptdefender3232/phantom/server/db"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (rpc *Server) GetHTTPC2Profiles(ctx context.Context, req *commonpb.Empty) (*clientpb.HTTPC2Configs, error) {
	c2Configs := clientpb.HTTPC2Configs{}
	httpC2Config, err := db.LoadHTTPC2s()
	if err != nil {
		return nil, rpcError(err)
	}

	c2Configs.Configs = httpC2Config

	return &c2Configs, nil
}

func (rpc *Server) GetHTTPC2ProfileByName(ctx context.Context, req *clientpb.C2ProfileReq) (*clientpb.HTTPC2Config, error) {
	httpC2Config, err := db.LoadHTTPC2ConfigByName(req.Name)
	if err != nil {
		return nil, rpcError(err)
	}

	return httpC2Config, nil
}

func (rpc *Server) SaveHTTPC2Profile(ctx context.Context, req *clientpb.HTTPC2ConfigReq) (*commonpb.Empty, error) {
	err := configs.CheckHTTPC2ConfigErrors(req.C2Config)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if req.Overwrite && req.C2Config.Name == "" {
		return nil, status.Error(codes.InvalidArgument, configs.ErrMissingC2ProfileName.Error())
	}

	httpC2Config, err := db.LoadHTTPC2ConfigByName(req.C2Config.Name)
	if err != nil {
		return nil, rpcError(err)
	}
	if httpC2Config.Name != "" && req.Overwrite == false {
		return nil, status.Error(codes.AlreadyExists, configs.ErrDuplicateC2ProfileName.Error())
	}

	if req.Overwrite {
		if httpC2Config.Name == "" {
			return nil, status.Error(codes.NotFound, configs.ErrC2ProfileNotFound.Error())
		}
		err = db.HTTPC2ConfigUpdate(req.C2Config, httpC2Config)
		if err != nil {
			log.Printf("Error:\n%s", err)
			os.Exit(-1)
		}
	} else {
		err = db.SaveHTTPC2Config(req.C2Config)
		if err != nil {
			log.Printf("Error:\n%s", err)
			os.Exit(-1)
		}
	}
	return &commonpb.Empty{}, nil
}
