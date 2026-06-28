package core


import (
	"sync"
	"time"

	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/gofrs/uuid"
)

type ImplantConnection struct {
	ID               string
	Send             chan *phantompb.Envelope
	RespMutex        *sync.RWMutex
	Resp             map[int64]chan *phantompb.Envelope
	Transport        string
	RemoteAddress    string
	LastMessage      time.Time
	LastMessageMutex *sync.RWMutex
	Cleanup          func()
}

func (c *ImplantConnection) GetLastMessage() time.Time {
	c.LastMessageMutex.RLock()
	defer c.LastMessageMutex.RUnlock()

	return c.LastMessage
}

func (c *ImplantConnection) UpdateLastMessage() {
	c.LastMessageMutex.Lock()
	defer c.LastMessageMutex.Unlock()

	c.LastMessage = time.Now()
}

func NewImplantConnection(transport string, remoteAddress string) *ImplantConnection {
	return &ImplantConnection{
		ID:               generateImplantConnectionID(),
		Send:             make(chan *phantompb.Envelope),
		RespMutex:        &sync.RWMutex{},
		LastMessageMutex: &sync.RWMutex{},
		Resp:             map[int64]chan *phantompb.Envelope{},
		Transport:        transport,
		RemoteAddress:    remoteAddress,
		Cleanup:          func() {},
	}
}

func generateImplantConnectionID() string {
	id, _ := uuid.NewV4()
	return id.String()
}

func (c *ImplantConnection) RequestResend(data []byte) {
	c.Send <- &phantompb.Envelope{
		Type: phantompb.MsgTunnelData,
		Data: data,
	}
}
