package core


import (
	"errors"

	consts "github.com/cryptdefender3232/phantom/client/constants"
	"github.com/cryptdefender3232/phantom/server/db"
	"github.com/cryptdefender3232/phantom/server/db/models"
	"github.com/cryptdefender3232/phantom/server/log"
	"github.com/gofrs/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	coreLog = log.NamedLogger("core", "hosts")
)

func StartEventAutomation() {
	go func() {
		for event := range EventBroker.Subscribe() {
			switch event.EventType {

			case consts.BeaconRegisteredEvent:
				if event.Beacon != nil {
					hostsBeaconCallback(event.Beacon)
				}
			case consts.SessionOpenedEvent:
				if event.Session != nil {
					hostsSessionCallback(event.Session)
				}
			}

		}
	}()
}

func hostsSessionCallback(session *Session) {
	coreLog.Debugf("Hosts session callback for %v", session.UUID)
	dbSession := db.Session()
	host, err := db.HostByHostUUID(session.UUID)
	coreLog.Debugf("Hosts query result: %v %v", host, err)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		coreLog.Error(err)
		return
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		coreLog.Infof("Session %v is from a new host", session.ID)
		err := dbSession.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "host_uuid"}},
			DoNothing: true,
		}).Create(&models.Host{
			HostUUID:      uuid.FromStringOrNil(session.UUID),
			Hostname:      session.Hostname,
			OSVersion:     session.OS,
			Locale:        session.Locale,
			IOCs:          []models.IOC{},
			ExtensionData: []models.ExtensionData{},
		}).Error
		if err != nil {
			coreLog.Error(err)
			return
		}
	}
}

func hostsBeaconCallback(beacon *models.Beacon) {
	coreLog.Debugf("Hosts beacon callback for %v", beacon.UUID)
	dbSession := db.Session()
	host, err := db.HostByHostUUID(beacon.UUID.String())
	coreLog.Debugf("Hosts query result: %v %v", host, err)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		coreLog.Error(err)
		return
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		coreLog.Infof("Beacon %v is from a new host", beacon.ID)
		err := dbSession.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "host_uuid"}},
			DoNothing: true,
		}).Create(&models.Host{
			HostUUID:      uuid.FromStringOrNil(beacon.UUID.String()),
			Hostname:      beacon.Hostname,
			OSVersion:     beacon.OS,
			Locale:        beacon.Locale,
			IOCs:          []models.IOC{},
			ExtensionData: []models.ExtensionData{},
		}).Error
		if err != nil {
			coreLog.Error(err)
			return
		}
	}
}
