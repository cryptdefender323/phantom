package rportfwd


import (
	"log"

	"context"
	"encoding/binary"
	"io"
	"math/rand"
	"net"
	"strconv"
	"sync"
	"time"

	"github.com/cryptdefender3232/phantom/implant/phantom/tcpproxy"
	"github.com/cryptdefender3232/phantom/implant/phantom/transports"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

var (
	Portfwds = portfwds{
		forwards: map[int]*Portfwd{},
		mutex:    &sync.RWMutex{},
	}

	portfwdID = 0
)

type PortfwdMeta struct {
	ID         int
	SessionID  string
	BindAddr   string
	RemoteAddr string
}

type Portfwd struct {
	ID           int
	TCPProxy     *tcpproxy.Proxy
	ChannelProxy *ChannelProxy
}

func (p *Portfwd) GetMetadata() *PortfwdMeta {
	return &PortfwdMeta{
		ID:         p.ID,
		BindAddr:   p.ChannelProxy.BindAddr,
		RemoteAddr: p.ChannelProxy.RemoteAddr,
	}
}

type portfwds struct {
	forwards map[int]*Portfwd
	mutex    *sync.RWMutex
}

func (f *portfwds) Add(tcpProxy *tcpproxy.Proxy, channelProxy *ChannelProxy) *Portfwd {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	portfwd := &Portfwd{
		ID:           nextPortfwdID(),
		TCPProxy:     tcpProxy,
		ChannelProxy: channelProxy,
	}
	f.forwards[portfwd.ID] = portfwd
	return portfwd
}

func (f *portfwds) Remove(portfwdID int) *Portfwd {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if portfwd, ok := f.forwards[portfwdID]; ok {
		portfwd.TCPProxy.Close()
		delete(f.forwards, portfwdID)
		return portfwd
	}
	return nil
}

func (f *portfwds) List() []*PortfwdMeta {
	f.mutex.RLock()
	defer f.mutex.RUnlock()
	portForwards := []*PortfwdMeta{}
	for _, portfwd := range f.forwards {
		portForwards = append(portForwards, portfwd.GetMetadata())
	}
	return portForwards
}

type ChannelProxy struct {
	Conn *transports.Connection

	BindAddr        string
	RemoteAddr      string
	KeepAlivePeriod time.Duration
	DialTimeout     time.Duration
}

func (p *ChannelProxy) HandleConn(src net.Conn) {
	log.Printf("[tcpproxy] Handling new connection")
	ctx := context.Background()
	var cancelContext context.CancelFunc
	if p.DialTimeout >= 0 {
		ctx, cancelContext = context.WithTimeout(ctx, p.dialTimeout())
	}
	if conn, ok := src.(*net.TCPConn); ok {
		log.Printf("[portfwd] Configuring keep alive")
		if p.KeepAlivePeriod < 0 {
			conn.SetKeepAlive(false)
		} else {
			conn.SetKeepAlive(true)
			if p.KeepAlivePeriod > 0 {
				conn.SetKeepAlivePeriod(p.KeepAlivePeriod)
			} else {
				conn.SetKeepAlivePeriod(30 * time.Second)
			}
		}
	}
	log.Printf("[rportfwd] Creating tcp tunnel")

	tId := NewTunnelID()
	log.Printf("[tcpproxy] Created new tunnel with id %d", tId)

	tunnel := transports.NewTunnel(
		tId,
		src,
		src,
	)
	p.Conn.AddTunnel(tunnel)
	cleanup := func(reason error) {
		log.Printf("[portfwd] Closing tunnel %d (%s)", tunnel.ID, reason)
		tunnel := p.Conn.Tunnel(tunnel.ID)
		if tunnel != nil {
			p.Conn.RemoveTunnel(tunnel.ID)
		}
		src.Close()
		cancelContext()
	}

	go func() {
		tWriter := tunnelWriter{
			tun:      tunnel,
			conn:     p.Conn,
			host:     p.Host(),
			port:     p.Port(),
			protocol: phantompb.PortFwdProtoTCP,
			tunnelID: tId,
		}
		n, err := io.Copy(tWriter, tunnel.Readers[0])
		_ = n
		log.Printf("[tunnel] Tunnel done, wrote %v bytes", n)

		cleanup(err)
	}()
}

func (p *ChannelProxy) HostPort() (string, uint32) {
	defaultPort := uint32(8080)
	host, rawPort, err := net.SplitHostPort(p.RemoteAddr)
	if err != nil {
		log.Printf("Failed to parse addr %s", p.RemoteAddr)
		return "", defaultPort
	}
	portNumber, err := strconv.Atoi(rawPort)
	if err != nil {
		log.Printf("Failed to parse number from %s", rawPort)
		return "", defaultPort
	}
	port := uint32(portNumber)
	if port < 1 || 65535 < port {
		log.Printf("Invalid port number %d", port)
		return "", defaultPort
	}
	return host, port
}

func (p *ChannelProxy) Port() uint32 {
	_, port := p.HostPort()
	return port
}

func (p *ChannelProxy) Host() string {
	host, _ := p.HostPort()
	return host
}

func (p *ChannelProxy) dialTimeout() time.Duration {
	if p.DialTimeout > 0 {
		return p.DialTimeout
	}
	return 30 * time.Second
}

func nextPortfwdID() int {
	portfwdID++
	return portfwdID
}

func NewTunnelID() uint64 {
	randBuf := make([]byte, 8)
	rand.Read(randBuf)
	return binary.LittleEndian.Uint64(randBuf)
}
