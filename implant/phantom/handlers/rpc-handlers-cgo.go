//go:build (linux && (386 || amd64)) || (darwin && (amd64 || arm64)) || (windows && amd64)

package handlers


import (
	"log"

	"github.com/cryptdefender3232/phantom/implant/phantom/screen"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"google.golang.org/protobuf/proto"
)

func screenshotHandler(data []byte, resp RPCResponse) {
	sc := &phantompb.ScreenshotReq{}
	err := proto.Unmarshal(data, sc)
	if err != nil {
		log.Printf("error decoding message: %v", err)
		return
	}
	log.Printf("Screenshot Request")
	scRes := &phantompb.Screenshot{}
	scRes.Data = screen.Screenshot()
	data, err = proto.Marshal(scRes)

	resp(data, err)
}
