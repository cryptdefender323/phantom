package handlers


import (

	"log"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/server/core"
	"github.com/cryptdefender3232/phantom/server/core/rtunnels"
	"google.golang.org/protobuf/proto"
)

type tunnelWriter struct {
	tun  *rtunnels.RTunnel
	conn *core.ImplantConnection
}

func (tw tunnelWriter) Write(data []byte) (int, error) {
	n := len(data)
	data, err := proto.Marshal(&phantompb.TunnelData{
		Sequence: tw.tun.WriteSequence(),
		Ack:      tw.tun.ReadSequence(),
		TunnelID: tw.tun.ID,
		Data:     data,
	})
	log.Printf("[tunnelWriter] Write %d bytes (write seq: %d) ack: %d", n, tw.tun.WriteSequence(), tw.tun.ReadSequence())
	tw.tun.IncWriteSequence()
	tw.conn.Send <- &phantompb.Envelope{
		Type: phantompb.MsgTunnelData,
		Data: data,
	}
	return n, err
}
