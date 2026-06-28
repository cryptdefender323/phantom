package core


import (
	"context"
	"errors"
	"io"
	"log"

	"github.com/cryptdefender3232/phantom/protobuf/rpcpb"
)

func TunnelLoop(ctx context.Context, rpc rpcpb.PhantomRPCClient) error {
	log.Println("Starting tunnel data loop ...")
	defer log.Printf("Warning: TunnelLoop exited")

	stream, err := rpc.TunnelData(ctx)

	if err != nil {
		return err
	}

	GetTunnels().SetStream(stream)
	defer GetTunnels().SetStream(nil)

	for {
		log.Printf("Waiting for TunnelData ...")
		incoming, err := stream.Recv()
		log.Printf("Recv stream msg: %v", incoming)
		log.Printf("Recv stream err: %s", err)

		if err == io.EOF {
			log.Printf("EOF Error: Tunnel data stream closed")
			return nil
		}
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return nil
			}
			log.Printf("Tunnel data read error: %s", err)
			return err
		}
		log.Printf("Received TunnelData for tunnel %d", incoming.TunnelID)
		tunnel := GetTunnels().Get(incoming.TunnelID)

		if tunnel != nil {
			data := incoming.GetData()

			log.Printf("This is data on tunnel %d: %s", tunnel.ID, data)

			if !incoming.Closed {
				log.Printf("Received data on tunnel %d", tunnel.ID)
				err = tunnel.RecvData(data)

				if err != nil {
					log.Printf("Warning! Error sending data to tunnel %d, %v", tunnel.ID, err)
				}
			} else {
				log.Printf("Closing tunnel %d", tunnel.ID)
				GetTunnels().Close(tunnel.ID)
			}
		} else {
			log.Printf("Received tunnel data for non-existent tunnel id %d", incoming.TunnelID)
		}
	}
}
