package tunnel_handlers


import (
	"context"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"log"


	"github.com/cryptdefender3232/phantom/implant/phantom/transports"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"google.golang.org/protobuf/proto"
)

func PortfwdReqHandler(envelope *phantompb.Envelope, connection *transports.Connection) {
	portfwdReq := &phantompb.PortfwdReq{}
	err := proto.Unmarshal(envelope.Data, portfwdReq)
	if err != nil {
		log.Printf("[portfwd] Failed to unmarshal protobuf %s", err)
		portfwdResp, _ := proto.Marshal(&phantompb.Portfwd{
			Response: &commonpb.Response{
				Err: err.Error(),
			},
		})
		reportError(envelope, connection, portfwdResp)
		return
	}

	var defaultDialer = new(net.Dialer)

	remoteAddress := fmt.Sprintf("%s:%d", portfwdReq.Host, portfwdReq.Port)
	log.Printf("[portfwd] Dialing -> %s", remoteAddress)

	ctx, cancelContext := context.WithCancel(context.Background())

	dst, err := defaultDialer.DialContext(ctx, "tcp", remoteAddress)
	if err != nil {
		log.Printf("[portfwd] Failed to dial remote address %s", err)
		cancelContext()
		portfwdResp, _ := proto.Marshal(&phantompb.Portfwd{
			Response: &commonpb.Response{
				Err: err.Error(),
			},
		})
		reportError(envelope, connection, portfwdResp)
		return
	}
	if conn, ok := dst.(*net.TCPConn); ok {
		log.Printf("[portfwd] Configuring keep alive")
		if portfwdReq.KeepAlive < 0 {
			conn.SetKeepAlive(false)
		} else {
			conn.SetKeepAlive(true)
			if portfwdReq.KeepAlive > 0 {
				conn.SetKeepAlivePeriod(time.Duration(portfwdReq.KeepAlive) * time.Second)
			} else {
				conn.SetKeepAlivePeriod(30 * time.Second)
			}
		}
	}

	log.Printf("[portfwd] Creating tcp tunnel")
	tunnel := transports.NewTunnel(
		portfwdReq.TunnelID,
		dst,
		dst,
	)
	connection.AddTunnel(tunnel)

	portfwdResp, _ := proto.Marshal(&phantompb.Portfwd{
		Port:     portfwdReq.Port,
		Host:     portfwdReq.Host,
		Protocol: phantompb.PortFwdProtoTCP,
		TunnelID: portfwdReq.TunnelID,
	})
	connection.Send <- &phantompb.Envelope{
		ID:   envelope.ID,
		Data: portfwdResp,
	}

	once := sync.Once{}
	cleanup := func(reason error) {
		once.Do(func() {
			log.Printf("[portfwd] Closing tunnel %d (%s)", tunnel.ID, reason)
			cleanupTunnel := connection.Tunnel(tunnel.ID)
			if cleanupTunnel == nil {
				return
			}

			tunnelClose, _ := proto.Marshal(&phantompb.TunnelData{
				Closed:   true,
				TunnelID: cleanupTunnel.ID,
			})
			connection.Send <- &phantompb.Envelope{
				Type: phantompb.MsgTunnelClose,
				Data: tunnelClose,
			}
			connection.RemoveTunnel(cleanupTunnel.ID)
			if dst != nil {
				dst.Close()
			}
			cancelContext()
		})
	}

	go func() {
		tWriter := tunnelWriter{
			tun:  tunnel,
			conn: connection,
		}
		n, err := io.Copy(tWriter, tunnel.Readers[0])
		_ = n
		log.Printf("[tunnel] Tunnel done, wrote %v bytes", n)

		cleanup(err)
	}()
}
