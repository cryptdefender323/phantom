package handlers


import (
	"sync"

	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/server/core"
)

type ServerHandler func(*core.ImplantConnection, []byte) *phantompb.Envelope

var (
	tunnelHandlerMutex = &sync.Mutex{}
)

func GetHandlers() map[uint32]ServerHandler {
	return map[uint32]ServerHandler{
		phantompb.MsgRegister:    registerSessionHandler,
		phantompb.MsgTunnelData:  tunnelDataHandler,
		phantompb.MsgTunnelClose: tunnelCloseHandler,
		phantompb.MsgPing:        pingHandler,
		phantompb.MsgSocksData:   socksDataHandler,

		phantompb.MsgBeaconRegister: beaconRegisterHandler,
		phantompb.MsgBeaconTasks:    beaconTasksHandler,

		phantompb.MsgPivotPeerEnvelope: pivotPeerEnvelopeHandler,
		phantompb.MsgPivotPeerFailure:  pivotPeerFailureHandler,
	}
}

func GetNonPivotHandlers() map[uint32]ServerHandler {
	return map[uint32]ServerHandler{
		phantompb.MsgRegister:    registerSessionHandler,
		phantompb.MsgTunnelData:  tunnelDataHandler,
		phantompb.MsgTunnelClose: tunnelCloseHandler,
		phantompb.MsgPing:        pingHandler,
		phantompb.MsgSocksData:   socksDataHandler,

	}
}
