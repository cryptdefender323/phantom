package core


import (
	"sync"

	"github.com/cryptdefender3232/phantom/protobuf/rpcpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

var (
	SocksTunnels = tcpTunnel{
		tunnels: map[uint64]*TcpTunnel{},
		mutex:   &sync.Mutex{},
	}
)

type TcpTunnel struct {
	ID                uint64
	SessionID         string
	ToImplantSequence uint64
	ToImplantMux      sync.Mutex

	FromImplant         chan *phantompb.SocksData
	FromImplantSequence uint64
	Client              rpcpb.PhantomRPC_SocksProxyServer
}

type tcpTunnel struct {
	tunnels map[uint64]*TcpTunnel
	mutex   *sync.Mutex
}

func (t *tcpTunnel) Create(sessionID string) *TcpTunnel {
	tunnelID := NewTunnelID()
	session := Sessions.Get(sessionID)
	tunnel := &TcpTunnel{
		ID:        tunnelID,
		SessionID: session.ID,
		FromImplant: make(chan *phantompb.SocksData),
	}
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.tunnels[tunnel.ID] = tunnel

	return tunnel
}

func (t *tcpTunnel) Close(tunnelID uint64) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	tunnel := t.tunnels[tunnelID]
	if tunnel == nil {
		return ErrInvalidTunnelID
	}
	delete(t.tunnels, tunnelID)
	close(tunnel.FromImplant)
	return nil
}

func (t *tcpTunnel) Get(tunnelID uint64) *TcpTunnel {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.tunnels[tunnelID]
}
