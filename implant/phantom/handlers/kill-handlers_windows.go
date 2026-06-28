//go:build windows

package handlers


import (
	"os"

	"github.com/cryptdefender3232/phantom/implant/phantom/transports"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"


	"syscall"

	"log"

	"google.golang.org/protobuf/proto"
)

var killHandlers = map[uint32]KillHandler{
	phantompb.MsgKillSessionReq: killHandler,
}

func GetKillHandlers() map[uint32]KillHandler {
	return killHandlers
}

func killHandler(data []byte, _ *transports.Connection) error {
	killReq := &phantompb.KillReq{}
	err := proto.Unmarshal(data, killReq)
	log.Println("KILL called")
	if err != nil {
		return err
	}
	var exitFunc *syscall.Proc
	if killReq.Force {
		exitFunc = syscall.MustLoadDLL("kernel32.dll").MustFindProc("ExitProcess")
	} else {
		exitFunc = syscall.MustLoadDLL("kernel32.dll").MustFindProc("ExitThread")
	}
	exitFunc.Call(uintptr(0))
	log.Println("Let's exit!")
	os.Exit(0)
	return nil
}
