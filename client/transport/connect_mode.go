package transport

import (
	"errors"
	"sync"

	"google.golang.org/grpc"
)

type MultiplayerConnectMode int

const (
	MultiplayerConnectDirect MultiplayerConnectMode = iota
	MultiplayerConnectEnableWG
)

type connectionCloser interface {
	Close() error
}

var (
	multiplayerConnectModeMu sync.RWMutex
	multiplayerConnectMode   = MultiplayerConnectDirect
	connClosers              sync.Map
)

func SetMultiplayerConnectMode(mode MultiplayerConnectMode) {
	multiplayerConnectModeMu.Lock()
	multiplayerConnectMode = mode
	multiplayerConnectModeMu.Unlock()
}

func getMultiplayerConnectMode() MultiplayerConnectMode {
	multiplayerConnectModeMu.RLock()
	mode := multiplayerConnectMode
	multiplayerConnectModeMu.RUnlock()
	return mode
}

func registerConnCloser(conn *grpc.ClientConn, closer connectionCloser) {
	if conn == nil || closer == nil {
		return
	}
	connClosers.Store(conn, closer)
}

func unregisterConnCloser(conn *grpc.ClientConn) connectionCloser {
	if conn == nil {
		return nil
	}
	if closer, ok := connClosers.LoadAndDelete(conn); ok {
		return closer.(connectionCloser)
	}
	return nil
}

func CloseGRPCConnection(conn *grpc.ClientConn) error {
	if conn == nil {
		return nil
	}

	var errs []error
	errs = append(errs, conn.Close())
	if closer := unregisterConnCloser(conn); closer != nil {
		errs = append(errs, closer.Close())
	}
	return errors.Join(errs...)
}
