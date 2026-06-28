package rportfwd


import (

	"log"

	"github.com/cryptdefender3232/phantom/implant/phantom/transports"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"google.golang.org/protobuf/proto"
)

type tunnelWriter struct {
	tun      *transports.Tunnel
	conn     *transports.Connection
	host     string
	port     uint32
	protocol int
	tunnelID uint64
}

func (tw tunnelWriter) Write(data []byte) (int, error) {
	n := len(data)
	createReverse := false
	rportfwdInfo := &phantompb.RPortfwd{}
	if tw.tun.WriteSequence() == 0 {
		createReverse = true
		rportfwdInfo.Host = tw.host
		rportfwdInfo.Port = tw.port
		rportfwdInfo.Protocol = int32(tw.protocol)
		rportfwdInfo.TunnelID = tw.tunnelID
	}
	data, err := proto.Marshal(&phantompb.TunnelData{
		Sequence:      tw.tun.WriteSequence(),
		Ack:           tw.tun.ReadSequence(),
		TunnelID:      tw.tun.ID,
		Data:          data,
		CreateReverse: createReverse,
		Rportfwd:      rportfwdInfo,
	})
	log.Printf("[tunnelWriter] Write %d bytes (write seq: %d) ack: %d", n, tw.tun.WriteSequence(), tw.tun.ReadSequence())
	tw.tun.IncWriteSequence()
	tw.conn.Send <- &phantompb.Envelope{
		Type: phantompb.MsgTunnelData,
		Data: data,
	}
	return n, err
}
