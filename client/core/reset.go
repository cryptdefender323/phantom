package core

import "net"

func ResetClientState() {
	for _, meta := range Portfwds.List() {
		Portfwds.Remove(meta.ID)
	}

	for _, meta := range SocksProxies.List() {
		SocksProxies.Remove(meta.ID)
	}
	SocksConnPool.Range(func(key, value any) bool {
		if conn, ok := value.(net.Conn); ok {
			_ = conn.Close()
		}
		SocksConnPool.Delete(key)
		return true
	})

	GetTunnels().Reset()

	CursedProcesses.Range(func(key, value any) bool {
		if cp, ok := value.(*CursedProcess); ok && cp != nil && cp.PortFwd != nil {
			Portfwds.Remove(cp.PortFwd.ID)
		}
		CursedProcesses.Delete(key)
		return true
	})
}
