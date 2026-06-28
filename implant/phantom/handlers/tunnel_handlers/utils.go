package tunnel_handlers


import (
	"github.com/cryptdefender3232/phantom/implant/phantom/transports"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

func reportError(envelope *phantompb.Envelope, connection *transports.Connection, data []byte) {
	connection.Send <- &phantompb.Envelope{
		Data: data,
		ID:   envelope.ID,
	}
}
