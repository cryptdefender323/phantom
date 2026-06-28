package models


import (
	"time"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/gofrs/uuid"
	"gorm.io/gorm"
)

type Host struct {
	ID        uuid.UUID `gorm:"primaryKey;->;<-:create;type:uuid;"`
	HostUUID  uuid.UUID `gorm:"type:uuid;unique"`
	CreatedAt time.Time `gorm:"->;<-:create;"`

	Hostname  string
	OSVersion string
	Locale    string

	IOCs          []IOC           `gorm:"foreignKey:HostID;references:HostUUID"`
	ExtensionData []ExtensionData `gorm:"foreignKey:HostID;references:HostUUID"`
}

func (h *Host) BeforeCreate(tx *gorm.DB) (err error) {
	h.ID, err = uuid.NewV4()
	if err != nil {
		return err
	}
	h.CreatedAt = time.Now()
	return nil
}

func (h *Host) ToProtobuf() *clientpb.Host {
	return &clientpb.Host{
		HostUUID:      h.HostUUID.String(),
		Hostname:      h.Hostname,
		OSVersion:     h.OSVersion,
		Locale:        h.Locale,
		IOCs:          h.iocsToProtobuf(),
		ExtensionData: h.extensionDataToProtobuf(),
		FirstContact:  h.CreatedAt.Unix(),
	}
}

func (h *Host) iocsToProtobuf() []*clientpb.IOC {
	iocs := []*clientpb.IOC{}
	for _, dbIOC := range h.IOCs {
		iocs = append(iocs, dbIOC.ToProtobuf())
	}
	return iocs
}

func (h *Host) extensionDataToProtobuf() map[string]*clientpb.ExtensionData {
	extData := map[string]*clientpb.ExtensionData{}
	for _, dbExtData := range h.ExtensionData {
		extData[dbExtData.Name] = &clientpb.ExtensionData{
			Output: dbExtData.Output,
		}
	}
	return extData
}

type IOC struct {
	gorm.Model

	ID        uuid.UUID `gorm:"primaryKey;->;<-:create;type:uuid;"`
	HostID    uuid.UUID `gorm:"type:uuid;"`
	CreatedAt time.Time `gorm:"->;<-:create;"`

	Path     string
	FileHash string
}

func (i *IOC) BeforeCreate(tx *gorm.DB) (err error) {
	i.ID, err = uuid.NewV4()
	if err != nil {
		return err
	}
	i.CreatedAt = time.Now()
	return nil
}

func (i *IOC) ToProtobuf() *clientpb.IOC {
	return &clientpb.IOC{
		Path:     i.Path,
		FileHash: i.FileHash,
		ID:       i.ID.String(),
	}
}

type ExtensionData struct {
	gorm.Model

	ID        uuid.UUID `gorm:"primaryKey;->;<-:create;type:uuid;"`
	HostID    uuid.UUID `gorm:"type:uuid;"`
	CreatedAt time.Time `gorm:"->;<-:create;"`

	Name   string
	Output string
}

func (e *ExtensionData) BeforeCreate(tx *gorm.DB) (err error) {
	e.ID, err = uuid.NewV4()
	if err != nil {
		return err
	}
	e.CreatedAt = time.Now()
	return nil
}
