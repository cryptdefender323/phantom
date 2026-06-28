//go:build windows

package transports

import (
	"io"
	"net/url"
	"sync"
	"time"

	"log"

	"github.com/cryptdefender3232/phantom/implant/phantom/transports/pivotclients"
	pb "github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"google.golang.org/protobuf/proto"
)

func namedPipeConnect(uri *url.URL) (*Connection, error) {
	send := make(chan *pb.Envelope)
	recv := make(chan *pb.Envelope)
	ctrl := make(chan struct{}, 1)
	pingCtrl := make(chan struct{}, 1)
	connection := &Connection{
		Send:    send,
		Recv:    recv,
		ctrl:    ctrl,
		tunnels: map[uint64]*Tunnel{},
		mutex:   &sync.RWMutex{},
		once:    &sync.Once{},
		IsOpen:  true,
		cleanup: func() {

			log.Printf("[namedpipe] lost connection, cleanup...")

			close(send)
			ctrl <- struct{}{}
			pingCtrl <- struct{}{}
			close(recv)
		},
	}

	connection.Stop = func() error {

		log.Printf("[namedpipe] Stop()")

		connection.Cleanup()
		return nil
	}

	connection.Start = func() error {
		opts := pivotclients.ParseNamedPipePivotOptions(uri)
		pivot, err := pivotclients.NamedPipePivotStartSession(uri, opts)
		if err != nil {
			return err
		}
		go func() {
			for {
				select {
				case <-pingCtrl:
					return
				case <-time.After(time.Minute):

					log.Printf("[namedpipe] peer ping...")

					data, _ := proto.Marshal(&pb.PivotPing{
						Nonce: uint32(time.Now().UnixNano()),
					})
					connection.Send <- &pb.Envelope{
						Type: pb.MsgPivotPeerPing,
						Data: data,
					}
					
					log.Printf("[namedpipe] server ping...")

					data, _ = proto.Marshal(&pb.PivotPing{
						Nonce: uint32(time.Now().UnixNano()),
					})
					connection.Send <- &pb.Envelope{
						Type: pb.MsgPivotServerPing,
						Data: data,
					}
				}
			}
		}()

		go func() {
			defer func() {
				connection.Cleanup()
			}()
			for envelope := range send {
				log.Printf("[namedpipe] send loop envelope type %d\n", envelope.Type)
				pivot.WriteEnvelope(envelope)
			}
		}()

		go func() {
			defer connection.Cleanup()
			for {
				envelope, err := pivot.ReadEnvelope()
				if err == io.EOF {
					break
				}
				if err != nil {
					log.Printf("[namedpipe] read envelope error: %s", err)
					continue
				}
				if envelope == nil {
					log.Printf("[namedpipe] read nil envelope")
					continue
				}
				if envelope.Type == pb.MsgPivotPeerPing {
					log.Printf("[namedpipe] received peer pong")
					continue
				}
				if err == nil {
					recv <- envelope
					log.Printf("[namedpipe] Receive loop envelope type %d\n", envelope.Type)
				}
			}
		}()

		return nil
	}

	return connection, nil
}

