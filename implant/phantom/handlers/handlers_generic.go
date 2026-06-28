//go:build !(linux || darwin || windows)

package handlers


import (
	"os"

	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

var (
	genericHandlers = map[uint32]RPCHandler{
		phantompb.MsgPing:               pingHandler,
		phantompb.MsgLsReq:              dirListHandler,
		phantompb.MsgDownloadReq:        downloadHandler,
		phantompb.MsgUploadReq:          uploadHandler,
		phantompb.MsgCdReq:              cdHandler,
		phantompb.MsgPwdReq:             pwdHandler,
		phantompb.MsgRmReq:              rmHandler,
		phantompb.MsgMkdirReq:           mkdirHandler,
		phantompb.MsgMvReq:              mvHandler,
		phantompb.MsgCpReq:              cpHandler,
		phantompb.MsgExecuteReq:         executeHandler,
		phantompb.MsgExecuteChildrenReq: executeChildrenHandler,
		phantompb.MsgSetEnvReq:          setEnvHandler,
		phantompb.MsgEnvReq:             getEnvHandler,
		phantompb.MsgUnsetEnvReq:        unsetEnvHandler,
		phantompb.MsgReconfigureReq:     reconfigureHandler,
		phantompb.MsgChtimesReq:         chtimesHandler,
		phantompb.MsgGrepReq:            grepHandler,

		phantompb.MsgRegisterWasmExtensionReq:   registerWasmExtensionHandler,
		phantompb.MsgDeregisterWasmExtensionReq: deregisterWasmExtensionHandler,
		phantompb.MsgListWasmExtensionsReq:      listWasmExtensionsHandler,
	}
)

func GetSystemHandlers() map[uint32]RPCHandler {
	return genericHandlers
}

func GetSystemPivotHandlers() map[uint32]TunnelHandler {
	return map[uint32]TunnelHandler{}
}

func getUid(fileInfo os.FileInfo) string {
	return ""
}

func getGid(fileInfo os.FileInfo) string {
	return ""
}
