package handlers


import (

	"log"

	"github.com/cryptdefender3232/phantom/implant/phantom/handlers/tunnel_handlers"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

var (
	tunnelHandlers = map[uint32]TunnelHandler{

		phantompb.MsgShellReq:       tunnel_handlers.ShellReqHandler,
		phantompb.MsgShellResizeReq: tunnel_handlers.ShellResizeReqHandler,

		phantompb.MsgPortfwdReq: tunnel_handlers.PortfwdReqHandler,
		phantompb.MsgSocksData:  tunnel_handlers.SocksReqHandler,

		phantompb.MsgExecWasmExtensionReq: tunnel_handlers.ExecWasmExtensionHandler,

		phantompb.MsgTunnelData:  tunnel_handlers.TunnelDataHandler,
		phantompb.MsgTunnelClose: tunnel_handlers.TunnelCloseHandler,
	}
)

func GetTunnelHandlers() map[uint32]TunnelHandler {
	log.Printf("[tunnel] Tunnel handlers %v", tunnelHandlers)
	return tunnelHandlers
}
