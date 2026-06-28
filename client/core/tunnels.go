package core


import (
	"errors"
	"log"
	"sync"

	"github.com/cryptdefender3232/phantom/protobuf/rpcpb"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

var (
	tunnelsStorage *tunnels

	tunnelsSingletonLock = &sync.Mutex{}
)

func GetTunnels() *tunnels {
	tunnelsSingletonLock.Lock()
	defer tunnelsSingletonLock.Unlock()

	if tunnelsStorage == nil {
		log.Println("Creating single instance of tunnels.")

		tunnelsStorage = &tunnels{
			tunnels:     &map[uint64]*TunnelIO{},
			mutex:       &sync.RWMutex{},
			streamMutex: &sync.Mutex{},
		}
	}

	return tunnelsStorage
}

type tunnels struct {
	tunnels     *map[uint64]*TunnelIO
	mutex       *sync.RWMutex
	streamMutex *sync.Mutex
	stream      rpcpb.PhantomRPC_TunnelDataClient
}

func (t *tunnels) SetStream(stream rpcpb.PhantomRPC_TunnelDataClient) {
	t.streamMutex.Lock()
	defer t.streamMutex.Unlock()

	log.Printf("Set stream")

	t.stream = stream
}

func (t *tunnels) Get(tunnelID uint64) *TunnelIO {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	log.Printf("Get tunnel %d", tunnelID)

	return (*t.tunnels)[tunnelID]
}

func (t *tunnels) send(tunnelData *phantompb.TunnelData) error {
	t.streamMutex.Lock()
	defer t.streamMutex.Unlock()

	if t.stream == nil {
		return errors.New("uninitizlied stream")
	}

	log.Printf("Private send to stream, tunnelId: %d", tunnelData.TunnelID)

	return t.stream.Send(tunnelData)
}

func (t *tunnels) Start(tunnelID uint64, sessionID string) *TunnelIO {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	tunnel := NewTunnelIO(tunnelID, sessionID)

	(*t.tunnels)[tunnelID] = tunnel

	go func(tunnel *TunnelIO) {
		tunnel.Open()
		log.Printf("Tunnel now is open, %d", tunnelID)

		for data := range tunnel.Send {
			log.Printf("Send %d bytes on tunnel %d", len(data), tunnel.ID)

			err := t.send(&phantompb.TunnelData{
				TunnelID:  tunnel.ID,
				SessionID: tunnel.SessionID,
				Data:      data,
			})

			if err != nil {
				log.Printf("Error sending, %s", err)
			}
		}

		log.Printf("Tunnel Send channel looks closed now. %d", tunnelID)
	}(tunnel)

	tunnel.Send <- make([]byte, 0)
	return tunnel
}

func (t *tunnels) Close(tunnelID uint64) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	log.Printf("Closing tunnel %d", tunnelID)

	tunnel := (*t.tunnels)[tunnelID]

	if tunnel != nil {
		tunnel.Close()

		delete((*t.tunnels), tunnelID)
	}
}

func (t *tunnels) CloseForSession(sessionID string) {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	log.Printf("Closing all tunnels for session %s", sessionID)

	for tunnelID, tunnel := range *t.tunnels {
		if tunnel.SessionID == sessionID {
			go func(tunnelID uint64) {
				GetTunnels().Close(tunnelID)
			}(tunnelID)
		}
	}
}

func (t *tunnels) Reset() {
	t.SetStream(nil)

	t.mutex.Lock()
	defer t.mutex.Unlock()

	for tunnelID, tunnel := range *t.tunnels {
		if tunnel != nil {
			_ = tunnel.Close()
		}
		delete(*t.tunnels, tunnelID)
	}
}
