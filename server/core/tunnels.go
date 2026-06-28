package core


import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"sync"
	"time"

	"github.com/cryptdefender3232/phantom/protobuf/rpcpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"google.golang.org/protobuf/proto"
)

var (
	Tunnels = tunnels{
		tunnels: map[uint64]*Tunnel{},
		mutex:   &sync.Mutex{},
	}

	ErrInvalidTunnelID = errors.New("invalid tunnel ID")
)

const (
	delayBeforeClose = 10 * time.Second
)

type Tunnel struct {
	ID        uint64
	SessionID string

	ToImplant         chan []byte
	ToImplantSequence uint64

	FromImplant         chan *phantompb.TunnelData
	FromImplantSequence uint64

	Client rpcpb.PhantomRPC_TunnelDataServer

	mutex               *sync.RWMutex
	lastDataMessageTime time.Time
}

func NewTunnel(id uint64, sessionID string) *Tunnel {
	return &Tunnel{
		ID:          id,
		SessionID:   sessionID,
		ToImplant:   make(chan []byte),
		FromImplant: make(chan *phantompb.TunnelData),

		mutex:               &sync.RWMutex{},
		lastDataMessageTime: time.Now(),
	}
}

func (t *Tunnel) setLastMessageTime() {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	t.lastDataMessageTime = time.Now()
}

func (t *Tunnel) GetLastMessageTime() time.Time {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	return t.lastDataMessageTime
}

func (t *Tunnel) SendDataFromImplant(tunnelData *phantompb.TunnelData) {
	t.setLastMessageTime()
	defer t.setLastMessageTime()

	t.FromImplant <- tunnelData
}

type tunnels struct {
	tunnels map[uint64]*Tunnel
	mutex   *sync.Mutex
}

func (t *tunnels) Create(sessionID string) *Tunnel {
	tunnelID := NewTunnelID()
	session := Sessions.Get(sessionID)

	tunnel := NewTunnel(
		tunnelID,
		session.ID,
	)

	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.tunnels[tunnel.ID] = tunnel

	return tunnel
}

func (t *tunnels) ScheduleClose(tunnelID uint64) {
	tunnel := t.Get(tunnelID)
	if tunnel == nil {
		return
	}

	timeDelta := time.Since(tunnel.GetLastMessageTime())

	coreLog.Printf("Scheduled close for channel %d (delta: %v)", tunnelID, timeDelta)

	if timeDelta >= delayBeforeClose {
		coreLog.Printf("Closing channel %d", tunnelID)
		t.Close(tunnelID)
	} else {
		coreLog.Printf("Rescheduling closing channel %d", tunnelID)
		time.Sleep(delayBeforeClose - timeDelta + time.Second)
		go t.ScheduleClose(tunnelID)
	}
}

func (t *tunnels) Close(tunnelID uint64) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	tunnel := t.tunnels[tunnelID]
	if tunnel == nil {
		return ErrInvalidTunnelID
	}
	tunnelClose, err := proto.Marshal(&phantompb.TunnelData{
		TunnelID:  tunnel.ID,
		SessionID: tunnel.SessionID,
		Closed:    true,
	})
	if err != nil {
		return err
	}
	data, err := proto.Marshal(&phantompb.Envelope{
		Type: phantompb.MsgTunnelClose,
		Data: tunnelClose,
	})
	if err != nil {
		return err
	}
	tunnel.ToImplant <- data
	delete(t.tunnels, tunnelID)
	close(tunnel.ToImplant)
	close(tunnel.FromImplant)
	return nil
}

func (t *tunnels) Get(tunnelID uint64) *Tunnel {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	return t.tunnels[tunnelID]
}

func NewTunnelID() uint64 {
	randBuf := make([]byte, 8)
	rand.Read(randBuf)
	return binary.LittleEndian.Uint64(randBuf)
}
