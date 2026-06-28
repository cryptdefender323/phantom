package core


import (
	"fmt"
	"net/url"
	"sync"
)

var (
	CursedProcesses = &sync.Map{}
)

type CursedProcess struct {
	SessionID         string
	PID               uint32
	BindTCPPort       int
	PortFwd           *Portfwd
	Platform          string
	ExePath           string
	ChromeUserDataDir string
}

func (c *CursedProcess) DebugURL() *url.URL {
	return &url.URL{
		Scheme: "http",
		Host:   fmt.Sprintf("localhost:%d", c.BindTCPPort),
		Path:   "/json",
	}
}

func CursedProcessBySessionID(sessionID string) []*CursedProcess {
	var cursedProcesses []*CursedProcess
	CursedProcesses.Range(func(key, value interface{}) bool {
		cursedProcess := value.(*CursedProcess)
		if cursedProcess.SessionID == sessionID {
			cursedProcesses = append(cursedProcesses, cursedProcess)
		}
		return true
	})
	return cursedProcesses
}

func CloseCursedProcesses(sessionID string) {
	CursedProcesses.Range(func(key, value interface{}) bool {
		cursedProcess := value.(*CursedProcess)
		if cursedProcess.SessionID == sessionID {
			defer func() {
				value, loaded := CursedProcesses.LoadAndDelete(key)
				if loaded {
					curse := value.(*CursedProcess)
					Portfwds.Remove(curse.PortFwd.ID)
				}
			}()
		}
		return true
	})
}

func CloseCursedProcessesByBindPort(sessionID string, bindPort int) {
	CursedProcesses.Range(func(key, value interface{}) bool {
		cursedProcess := value.(*CursedProcess)
		if cursedProcess.SessionID == sessionID && cursedProcess.BindTCPPort == bindPort {
			defer func() {
				value, loaded := CursedProcesses.LoadAndDelete(key)
				if loaded {
					curse := value.(*CursedProcess)
					Portfwds.Remove(curse.PortFwd.ID)
				}
			}()
		}
		return true
	})
}
