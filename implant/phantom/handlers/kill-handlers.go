//go:build !windows

package handlers


import (
	"os"
	"time"

	"github.com/cryptdefender3232/phantom/implant/phantom/transports"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"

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
	log.Println("Let's exit!")
	go func() {
		time.Sleep(time.Second)
		os.Exit(0)
	}()
	return nil
}
