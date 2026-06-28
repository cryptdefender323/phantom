package tunnel_handlers


import (

	"log"

	"github.com/cryptdefender3232/phantom/implant/phantom/transports"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"google.golang.org/protobuf/proto"
)

func TunnelCloseHandler(envelope *phantompb.Envelope, connection *transports.Connection) {
	tunnelClose := &phantompb.TunnelData{
		Closed: true,
	}
	proto.Unmarshal(envelope.Data, tunnelClose)
	tunnel := connection.Tunnel(tunnelClose.TunnelID)
	if tunnel != nil {
		log.Printf("[tunnel] Closing tunnel with id %d", tunnel.ID)
		connection.RemoveTunnel(tunnel.ID)
		tunnel.Close()
		tunnelDataCache.DeleteTun(tunnel.ID)
	} else {
		log.Printf("[tunnel][tunnelCloseHandler] Received close message for unknown tunnel id %d", tunnelClose.TunnelID)
	}
}
