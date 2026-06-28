package pivots


import (
	pb "github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

var SupportedPivotListeners = map[pb.PivotType]CreateListener{
	pb.PivotType_TCP:       CreateTCPPivotListener,
	pb.PivotType_NamedPipe: CreateNamedPipePivotListener,
}
