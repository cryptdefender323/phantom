package transport

import (
	"sync"

	"google.golang.org/grpc/keepalive"
)

var (
	kaMu     sync.RWMutex
	kaParams *keepalive.ClientParameters
)

func SetKeepaliveParams(p keepalive.ClientParameters) {
	kaMu.Lock()
	kaParams = &p
	kaMu.Unlock()
}

func getKeepaliveParams() (keepalive.ClientParameters, bool) {
	kaMu.RLock()
	p := kaParams
	kaMu.RUnlock()
	if p == nil {
		return keepalive.ClientParameters{}, false
	}
	return *p, true
}
