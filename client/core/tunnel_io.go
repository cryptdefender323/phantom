package core


import (
	"bytes"
	"errors"
	"io"
	"log"
	"sync"
)

type TunnelIO struct {
	ID        uint64
	SessionID string

	Send chan []byte
	Recv chan []byte

	isOpen bool
	mutex  *sync.RWMutex
}

func NewTunnelIO(tunnelID uint64, sessionID string) *TunnelIO {
	log.Printf("New tunnel!: %d", tunnelID)

	return &TunnelIO{
		ID:        tunnelID,
		SessionID: sessionID,
		Send:      make(chan []byte),
		Recv:      make(chan []byte),
		isOpen:    false,
		mutex:     &sync.RWMutex{},
	}
}

func (tun *TunnelIO) Write(data []byte) (int, error) {
	if !tun.IsOpen() {
		log.Printf("Warning: Write on closed tunnel %d", tun.ID)
		return 0, io.EOF
	}

	dataCopy := make([]byte, len(data))
	n := copy(dataCopy, data)

	log.Printf("Write %d bytes", n)
	log.Printf("This bytes is: %s", dataCopy)

	tun.Send <- dataCopy

	return n, nil
}

func (tun *TunnelIO) Read(data []byte) (int, error) {
	recvData, ok := <-tun.Recv
	if !ok {
		log.Printf("Warning: Read on closed tunnel %d", tun.ID)
		return 0, io.EOF
	}

	var buff bytes.Buffer
	log.Printf("Read %d bytes", len(recvData))
	buff.Write(recvData)

	n := copy(data, buff.Bytes())
	return n, nil
}

func (tun *TunnelIO) Close() error {
	tun.mutex.Lock()
	defer tun.mutex.Unlock()

	if !tun.isOpen {
		log.Printf("Warning: Close on closed tunnel %d", tun.ID)

		return nil
	}

	log.Printf("Close tunnel %d", tun.ID)

	tun.isOpen = false

	close(tun.Recv)
	close(tun.Send)

	return nil
}

func (tun *TunnelIO) IsOpen() bool {
	tun.mutex.RLock()
	defer tun.mutex.RUnlock()

	return tun.isOpen
}

func (tun *TunnelIO) Open() error {
	tun.mutex.Lock()
	defer tun.mutex.Unlock()

	if tun.isOpen {
		return errors.New("tunnel relady in open state")
	}

	log.Printf("Open tunnel %d", tun.ID)

	tun.isOpen = true

	return nil
}

func (tun *TunnelIO) RecvData(data []byte) error {
	tun.mutex.Lock()
	defer tun.mutex.Unlock()

	if !tun.isOpen {
		return errors.New("closed tunnel")
	}

	tun.Recv <- data

	return nil
}
