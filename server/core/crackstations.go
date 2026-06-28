package core


import (
	"errors"
	"sync"

	consts "github.com/cryptdefender3232/phantom/client/constants"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
)

var (
	crackers = &sync.Map{}

	ErrDuplicateHosts = errors.New("only one crackstation instance per host")
)

func NewCrackstation(station *clientpb.Crackstation) *Crackstation {
	return &Crackstation{
		HostUUID:   station.HostUUID,
		Station:    station,
		Events:     make(chan *clientpb.Event, 8),
		statusLock: &sync.RWMutex{},
	}
}

type Crackstation struct {
	HostUUID string
	Station  *clientpb.Crackstation
	Events   chan *clientpb.Event

	status     *clientpb.CrackstationStatus
	statusLock *sync.RWMutex
}

func (c *Crackstation) UpdateStatus(status *clientpb.CrackstationStatus) {
	c.statusLock.Lock()
	defer c.statusLock.Unlock()
	c.status = status
}

func (c *Crackstation) GetStatus() *clientpb.CrackstationStatus {
	c.statusLock.RLock()
	defer c.statusLock.RUnlock()
	return c.status
}

func AddCrackstation(crack *Crackstation) error {
	_, loaded := crackers.LoadOrStore(crack.Station.HostUUID, crack)
	if loaded {
		return ErrDuplicateHosts
	}
	EventBroker.Publish(Event{
		EventType: consts.CrackstationConnected,
		Data:      []byte(crack.Station.HostUUID),
	})
	return nil
}

func GetCrackstation(hostUUID string) *Crackstation {
	cracker, ok := crackers.Load(hostUUID)
	if !ok {
		return nil
	}
	return cracker.(*Crackstation)
}

func AllCrackstations() []*clientpb.Crackstation {
	externalCrackers := []*clientpb.Crackstation{}
	crackers.Range(func(key, value interface{}) bool {
		crackStation := value.(*Crackstation)
		externalCrackers = append(externalCrackers, crackStation.Station)
		return true
	})
	return externalCrackers
}

func RemoveCrackstation(hostUUID string) {
	_, loaded := crackers.LoadAndDelete(hostUUID)
	if loaded {
		EventBroker.Publish(Event{
			EventType: consts.CrackstationDisconnected,
			Data:      []byte(hostUUID),
		})
	}
}
