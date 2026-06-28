package tunnel_handlers


import (

	"log"

	"github.com/cryptdefender3232/phantom/implant/phantom/transports"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"google.golang.org/protobuf/proto"
)

func TunnelDataHandler(envelope *phantompb.Envelope, connection *transports.Connection) {
	tunnelData := &phantompb.TunnelData{}
	proto.Unmarshal(envelope.Data, tunnelData)
	tunnel := connection.Tunnel(tunnelData.TunnelID)
	if tunnel != nil {

		log.Printf("[tunnel] Cache tunnel %d (seq: %d)", tunnel.ID, tunnelData.Sequence)

		tunnelDataCache.Add(tunnel.ID, tunnelData.Sequence, tunnelData)


		for recv, ok := tunnelDataCache.Get(tunnel.ID, tunnel.ReadSequence()); ok; recv, ok = tunnelDataCache.Get(tunnel.ID, tunnel.ReadSequence()) {
			log.Printf("[tunnel] Write %d bytes to tunnel %d (read seq: %d)", len(recv.Data), recv.TunnelID, recv.Sequence)
			tunnel.Writer.Write(recv.Data)

			tunnelDataCache.DeleteSeq(tunnel.ID, tunnel.ReadSequence())
			tunnel.IncReadSequence()

			log.Printf("[message just received] %v", tunnelData)
		}

		if tunnelDataCache.Len(tunnel.ID) > 3 {
			data, err := proto.Marshal(&phantompb.TunnelData{
				Sequence: tunnel.WriteSequence(),
				Ack:      tunnel.ReadSequence(),
				Resend:   true,
				TunnelID: tunnel.ID,
				Data:     []byte{},
			})
			if err != nil {
				log.Printf("[shell] Failed to marshal protobuf %s", err)
			} else {
				log.Printf("[tunnel] Requesting resend of tunnelData seq: %d", tunnel.ReadSequence())
				connection.RequestResend(data)
			}
		}

	} else {
		log.Printf("[tunnel] Received data for nil tunnel %d", tunnelData.TunnelID)
		log.Printf("[message just transfered] %v", tunnelData)
	}
}
