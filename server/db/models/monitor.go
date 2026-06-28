package models


import (
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/gofrs/uuid"
	"gorm.io/gorm"
)

type MonitoringProvider struct {
	ID          uuid.UUID `gorm:"primaryKey;->;<-:create;type:uuid;"`
	Type        string
	APIKey      string
	APIPassword string
}


func (m *MonitoringProvider) BeforeCreate(tx *gorm.DB) (err error) {
	m.ID, err = uuid.NewV4()
	if err != nil {
		return err
	}
	return nil
}

func (m *MonitoringProvider) ToProtobuf() *clientpb.MonitoringProvider {
	return &clientpb.MonitoringProvider{
		ID:          m.ID.String(),
		Type:        m.Type,
		APIKey:      m.APIKey,
		APIPassword: m.APIPassword,
	}
}

func MonitorFromProtobuf(m *clientpb.MonitoringProvider) MonitoringProvider {
	uuid, _ := uuid.FromString(m.ID)
	return MonitoringProvider{
		ID:          uuid,
		Type:        m.Type,
		APIKey:      m.APIKey,
		APIPassword: m.APIPassword,
	}
}
