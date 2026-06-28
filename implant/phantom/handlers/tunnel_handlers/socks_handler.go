package tunnel_handlers


import (

	"log"

	"errors"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/cryptdefender3232/phantom/implant/phantom/transports"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/things-go/go-socks5"
	"google.golang.org/protobuf/proto"
)

const (
	inactivityCheckInterval = 4 * time.Second
	inactivityTimeout       = 15 * time.Second
)

type socksTunnelPool struct {
	tunnels      *sync.Map
	lastActivity *sync.Map
}

var socksTunnels = socksTunnelPool{
	tunnels:      &sync.Map{},
	lastActivity: &sync.Map{},
}

var socksServer *socks5.Server

func init() {
	socksServer = socks5.NewServer()
	socksTunnels.startCleanupMonitor()
}

func SocksReqHandler(envelope *phantompb.Envelope, connection *transports.Connection) {
	socksData := &phantompb.SocksData{}
	err := proto.Unmarshal(envelope.Data, socksData)
	if err != nil {
		log.Printf("[socks] Failed to unmarshal protobuf %s", err)
		return
	}
	time.Sleep(10 * time.Millisecond)

	if socksData.CloseConn {
		if tunnel, ok := socksTunnels.tunnels.LoadAndDelete(socksData.TunnelID); ok {
			if ch, ok := tunnel.(chan []byte); ok {
				close(ch)
			}
		}
		socksTunnels.lastActivity.Delete(socksData.TunnelID)
		return
	}

	if socksData.Data == nil {
		return
	}

	socksTunnels.recordActivity(socksData.TunnelID)

	log.Printf("[socks] User to Client to (server to implant) Data Sequence %d, Data Size %d\n", socksData.Sequence, len(socksData.Data))

	if socksData.Username != "" && socksData.Password != "" {
		cred := socks5.StaticCredentials{
			socksData.Username: socksData.Password,
		}
		auth := socks5.UserPassAuthenticator{Credentials: cred}
		socksServer = socks5.NewServer(
			socks5.WithAuthMethods([]socks5.Authenticator{auth}),
		)
	}

	log.Printf("[socks] Server: %v", socksServer)

	if tunnel, ok := socksTunnels.tunnels.Load(socksData.TunnelID); !ok {
		tunnelChan := make(chan []byte, 100)
		socksTunnels.tunnels.Store(socksData.TunnelID, tunnelChan)
		tunnelChan <- socksData.Data
		err := socksServer.ServeConn(&socks{stream: socksData, conn: connection})
		if err != nil {
			log.Printf("[socks] Failed to serve connection: %v", err)
			socksTunnels.tunnels.Delete(socksData.TunnelID)
			return
		}
	} else {
		tunnel.(chan []byte) <- socksData.Data
	}
}

var _ net.Conn = &socks{}

type socks struct {
	stream *phantompb.SocksData
	conn   *transports.Connection
	Sequence uint64
}

func (s *socks) Read(b []byte) (n int, err error) {
	time.Sleep(10 * time.Millisecond)

	channel, ok := socksTunnels.tunnels.Load(s.stream.TunnelID)
	if !ok {
		return 0, errors.New("[socks] invalid tunnel id")
	}

	socksTunnels.recordActivity(s.stream.TunnelID)
	data := <-channel.(chan []byte)
	return copy(b, data), nil
}

func (s *socks) Write(b []byte) (n int, err error) {
	time.Sleep(10 * time.Millisecond)

	socksTunnels.recordActivity(s.stream.TunnelID)
	data, err := proto.Marshal(&phantompb.SocksData{
		TunnelID: s.stream.TunnelID,
		Data:     b,
		Sequence: atomic.LoadUint64(&s.Sequence),
	})
	if !s.conn.IsOpen {
		return 0, err
	}
	log.Printf("[socks] (implant to Server) to Client to User Data Sequence %d, Data Size %d Data %v\n", atomic.LoadUint64(&s.Sequence), len(b), b)
	s.conn.Send <- &phantompb.Envelope{
		Type: phantompb.MsgSocksData,
		Data: data,
	}

	atomic.AddUint64(&s.Sequence, 1)
	return len(b), err
}

func (s *socks) Close() error {
	time.Sleep(10 * time.Millisecond)

	channel, ok := socksTunnels.tunnels.LoadAndDelete(s.stream.TunnelID)
	if !ok {
		return errors.New("[socks] can't close unknown channel")
	}
	close(channel.(chan []byte))

	data, err := proto.Marshal(&phantompb.SocksData{
		TunnelID:  s.stream.TunnelID,
		CloseConn: true,
	})
	if !s.conn.IsOpen {
		return err
	}
	s.conn.Send <- &phantompb.Envelope{
		Type: phantompb.MsgSocksData,
		Data: data,
	}
	return err
}

func (c *socks) LocalAddr() net.Addr {
	return nil
}

func (c *socks) RemoteAddr() net.Addr {
	return &net.IPAddr{
		IP:   net.IPv4(127, 0, 0, 1),
		Zone: "",
	}
}

func (c *socks) SetDeadline(t time.Time) error {
	return nil
}

func (c *socks) SetReadDeadline(t time.Time) error {
	return nil
}

func (c *socks) SetWriteDeadline(t time.Time) error {
	return nil
}

func (s *socksTunnelPool) recordActivity(tunnelID uint64) {
	s.lastActivity.Store(tunnelID, time.Now())
}

func (s *socksTunnelPool) startCleanupMonitor() {
	go func() {
		ticker := time.NewTicker(inactivityCheckInterval)
		defer ticker.Stop()

		for range ticker.C {
			s.tunnels.Range(func(key, value interface{}) bool {
				tunnelID := key.(uint64)
				lastActivityI, exists := s.lastActivity.Load(tunnelID)
				if !exists {
					s.recordActivity(tunnelID)
					return true
				}

				lastActivity := lastActivityI.(time.Time)
				if time.Since(lastActivity) > inactivityTimeout {
					if ch, ok := value.(chan []byte); ok {
						close(ch)
					}
					s.tunnels.Delete(tunnelID)
					s.lastActivity.Delete(tunnelID)
				}
				return true
			})
		}
	}()
}
