package rpc


import (
	"context"
	"strings"
	"time"

	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/server/core"
	"github.com/cryptdefender3232/phantom/server/db"
	"github.com/cryptdefender3232/phantom/server/db/models"
	"google.golang.org/protobuf/proto"
)

func (rpc *Server) Kill(ctx context.Context, kill *phantompb.KillReq) (*commonpb.Empty, error) {
	var (
		beacon *models.Beacon
		err    error
	)

	if kill == nil || kill.Request == nil {
		return &commonpb.Empty{}, ErrMissingRequestField
	}

	session := core.Sessions.Get(kill.Request.SessionID)
	if session == nil {
		beacon, err = db.BeaconByID(kill.Request.BeaconID)
		if err != nil {
			return &commonpb.Empty{}, ErrInvalidBeaconID
		} else {
			return rpc.killBeacon(kill, beacon)
		}
	}
	return rpc.killSession(kill, session)
}

func (rpc *Server) killSession(kill *phantompb.KillReq, session *core.Session) (*commonpb.Empty, error) {
	data, err := proto.Marshal(kill)
	if err != nil {
		return nil, rpcError(err)
	}
	timeout := time.Duration(kill.Request.GetTimeout())
	go session.Request(phantompb.MsgNumber(kill), timeout, data)
	core.Sessions.Remove(session.ID)
	return &commonpb.Empty{}, nil
}

func (rpc *Server) killBeacon(kill *phantompb.KillReq, beacon *models.Beacon) (*commonpb.Empty, error) {
	resp := &commonpb.Empty{}
	request := kill.GetRequest()
	request.SessionID = ""
	request.Async = true
	request.BeaconID = beacon.ID.String()
	reqData, err := proto.Marshal(request)
	if err != nil {
		return nil, rpcError(err)
	}
	task, err := beacon.Task(&phantompb.Envelope{
		Type: phantompb.MsgKillSessionReq,
		Data: reqData,
	})
	if err != nil {
		return nil, rpcError(err)
	}
	parts := strings.Split(string(kill.ProtoReflect().Descriptor().FullName().Name()), ".")
	name := parts[len(parts)-1]
	task.Description = name
	err = db.Session().Save(task).Error
	if err != nil {
		return nil, rpcError(err)
	}
	return resp, nil
}
