package rpc


import (
	"context"
	"runtime"
	"strings"
	"time"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/rpcpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/server/core"
	"github.com/cryptdefender3232/phantom/server/db"
	"github.com/cryptdefender3232/phantom/server/log"
	"github.com/cryptdefender3232/phantom/server/notifications"
	"github.com/cryptdefender3232/phantom/server/version"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

var (
	rpcLog = log.NamedLogger("rpc", "server")
)

const (
	minTimeout = time.Duration(30 * time.Second)
)

type Server struct {
	rpcpb.UnimplementedPhantomRPCServer
}

type GenericRequest interface {
	Reset()
	String() string
	ProtoMessage()
	ProtoReflect() protoreflect.Message

	GetRequest() *commonpb.Request
}

type GenericResponse interface {
	Reset()
	String() string
	ProtoMessage()
	ProtoReflect() protoreflect.Message

	GetResponse() *commonpb.Response
}

func NewServer() *Server {
	core.StartEventAutomation()
	notifications.Start()
	return &Server{}
}

func (rpc *Server) GetVersion(ctx context.Context, _ *commonpb.Empty) (*clientpb.Version, error) {
	dirty := version.GitDirty != ""
	semVer := version.SemanticVersion()
	compiled, _ := version.Compiled()
	return &clientpb.Version{
		Major:      int32(semVer[0]),
		Minor:      int32(semVer[1]),
		Patch:      int32(semVer[2]),
		Commit:     version.GitCommit,
		Dirty:      dirty,
		CompiledAt: compiled.Unix(),
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
	}, nil
}

func (rpc *Server) GenericHandler(req GenericRequest, resp GenericResponse) error {
	var err error
	request := req.GetRequest()
	if request == nil {
		return ErrMissingRequestField
	}
	if request.Async {
		err = rpc.asyncGenericHandler(req, resp)
		return rpcError(err)
	}

	session := core.Sessions.Get(request.SessionID)
	if session == nil {
		return ErrInvalidSessionID
	}

	reqData, err := proto.Marshal(req)
	if err != nil {
		return rpcError(err)
	}

	data, err := session.Request(phantompb.MsgNumber(req), rpc.getTimeout(req), reqData)
	if err != nil {
		return rpcError(err)
	}
	err = proto.Unmarshal(data, resp)
	if err != nil {
		return rpcError(err)
	}
	return rpcError(rpc.getError(resp))
}

func (rpc *Server) asyncGenericHandler(req GenericRequest, resp GenericResponse) error {
	request := req.GetRequest()
	if request == nil {
		return ErrMissingRequestField
	}

	beacon, err := db.BeaconByID(request.BeaconID)
	if beacon == nil || err != nil {
		rpcLog.Errorf("Invalid beacon ID in request: %s", err)
		return ErrInvalidBeaconID
	}

	request.SessionID = ""
	request.BeaconID = ""
	reqData, err := proto.Marshal(req)
	if err != nil {
		return rpcError(err)
	}
	taskResponse := resp.GetResponse()
	taskResponse.Async = true
	taskResponse.BeaconID = beacon.ID.String()
	task, err := beacon.Task(&phantompb.Envelope{
		Type: phantompb.MsgNumber(req),
		Data: reqData,
	})
	if err != nil {
		rpcLog.Errorf("Database error: %s", err)
		return ErrDatabaseFailure
	}
	parts := strings.Split(string(req.ProtoReflect().Descriptor().FullName().Name()), ".")
	name := parts[len(parts)-1]
	task.Description = name
	err = db.Session().Save(task).Error
	if err != nil {
		rpcLog.Errorf("Database error: %s", err)
		return ErrDatabaseFailure
	}
	taskResponse.TaskID = task.ID.String()
	rpcLog.Debugf("Successfully tasked beacon: %#v", taskResponse)
	return nil
}

func (rpc *Server) getClientCommonName(ctx context.Context) string {
	client, ok := peer.FromContext(ctx)
	if !ok {
		return ""
	}
	tlsAuth, ok := client.AuthInfo.(credentials.TLSInfo)
	if !ok {
		return ""
	}
	if len(tlsAuth.State.VerifiedChains) == 0 || len(tlsAuth.State.VerifiedChains[0]) == 0 {
		return ""
	}
	if tlsAuth.State.VerifiedChains[0][0].Subject.CommonName != "" {
		return tlsAuth.State.VerifiedChains[0][0].Subject.CommonName
	}
	return ""
}

func (rpc *Server) getTimeout(req GenericRequest) time.Duration {
	timeout := req.GetRequest().Timeout
	if time.Duration(timeout) < time.Second {
		return minTimeout
	}
	return time.Duration(timeout)
}

func (rpc *Server) getError(resp GenericResponse) error {
	respHeader := resp.GetResponse()
	if respHeader != nil && respHeader.Err != "" {
		return status.Error(codes.FailedPrecondition, respHeader.Err)
	}
	return nil
}
