package rpc


import (
	"context"
	"time"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/server/core"
	"github.com/cryptdefender3232/phantom/server/db"
	"google.golang.org/protobuf/proto"
)

func (rpc *Server) GetSessions(ctx context.Context, _ *commonpb.Empty) (*clientpb.Sessions, error) {
	resp := &clientpb.Sessions{
		Sessions: []*clientpb.Session{},
	}
	for _, session := range core.Sessions.All() {
		build, err := db.ImplantBuildByName(session.Name)
		if err == nil && build != nil {
			if build.Burned {
				session.Burned = true
			}
		}
		resp.Sessions = append(resp.Sessions, session.ToProtobuf())
	}
	return resp, nil
}

func (rpc *Server) KillSession(ctx context.Context, kill *phantompb.KillReq) (*commonpb.Empty, error) {
	if kill == nil || kill.Request == nil {
		return &commonpb.Empty{}, ErrMissingRequestField
	}

	session := core.Sessions.Get(kill.Request.SessionID)
	if session == nil {
		return &commonpb.Empty{}, ErrInvalidSessionID
	}
	core.Sessions.Remove(session.ID)
	data, err := proto.Marshal(kill)
	if err != nil {
		return nil, rpcError(err)
	}
	timeout := time.Duration(kill.Request.GetTimeout())
	session.Request(phantompb.MsgNumber(kill), timeout, data)
	return &commonpb.Empty{}, nil
}

func (rpc *Server) OpenSession(ctx context.Context, openSession *phantompb.OpenSession) (*phantompb.OpenSession, error) {
	resp := &phantompb.OpenSession{Response: &commonpb.Response{}}
	err := rpc.GenericHandler(openSession, resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (rpc *Server) CloseSession(ctx context.Context, closeSession *phantompb.CloseSession) (*commonpb.Empty, error) {
	if closeSession == nil || closeSession.Request == nil {
		return nil, ErrMissingRequestField
	}

	session := core.Sessions.Get(closeSession.Request.SessionID)
	if session == nil {
		return nil, ErrInvalidSessionID
	}

	closeWait := make(chan struct{})
	go func() {
		select {
		case session.Connection.Send <- &phantompb.Envelope{Type: phantompb.MsgCloseSession}:
		case <-time.After(time.Second * 3):
		}
		closeWait <- struct{}{}
	}()

	<-closeWait
	core.Sessions.Remove(session.ID)

	return &commonpb.Empty{}, nil
}
