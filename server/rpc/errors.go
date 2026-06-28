package rpc


import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/cryptdefender3232/phantom/server/core"
	"github.com/cryptdefender3232/phantom/server/db"
	"github.com/cryptdefender3232/phantom/server/db/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrInvalidBeaconID = status.Error(codes.InvalidArgument, "Invalid beacon ID")
	ErrInvalidBeaconTaskID = status.Error(codes.InvalidArgument, "Invalid beacon task ID")

	ErrInvalidSessionID = status.Error(codes.InvalidArgument, "Invalid session ID")

	ErrMissingRequestField = status.Error(codes.InvalidArgument, "Missing session request field")
	ErrAsyncNotSupported = status.Error(codes.Unavailable, "Async not supported for this command")
	ErrDatabaseFailure = status.Error(codes.Internal, "Database operation failed")

	ErrInvalidName = status.Error(codes.InvalidArgument, "Invalid session name, alphanumerics and _-. only")
	ErrBuildExists = status.Error(codes.AlreadyExists, "Build already exists")

	ErrInvalidBeaconTaskCancelState = status.Error(codes.InvalidArgument, fmt.Sprintf("Invalid task state, must be '%s' to cancel", models.PENDING))
)

func rpcError(err error) error {
	if err == nil {
		return nil
	}

	if st, ok := status.FromError(err); ok && st.Code() != codes.Unknown {
		return err
	}

	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, err.Error())
	case errors.Is(err, core.ErrImplantTimeout):
		return status.Error(codes.DeadlineExceeded, err.Error())
	case errors.Is(err, core.ErrUnknownMessageType):
		return status.Error(codes.Unimplemented, err.Error())
	case errors.Is(err, core.ErrInvalidTunnelID):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, core.ErrDuplicateHosts):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, core.ErrDuplicateExternalBuilderName):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, db.ErrRecordNotFound):
		return status.Error(codes.NotFound, err.Error())
	case os.IsNotExist(err):
		return status.Error(codes.NotFound, err.Error())
	case os.IsPermission(err):
		return status.Error(codes.PermissionDenied, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
