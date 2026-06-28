package models

import (
	"time"

	"github.com/gofrs/uuid"
	"gorm.io/gorm"
)

type WGKeys struct {
	ID        uuid.UUID `gorm:"primaryKey;->;<-:create;type:uuid;"`
	CreatedAt time.Time `gorm:"->;<-:create;"`
	PrivKey   string
	PubKey    string
}

type MultiplayerWGKeys struct {
	ID        uuid.UUID `gorm:"primaryKey;->;<-:create;type:uuid;"`
	CreatedAt time.Time `gorm:"->;<-:create;"`
	PrivKey   string
	PubKey    string
}

func (c *WGKeys) BeforeCreate(tx *gorm.DB) (err error) {
	return initWGKeysModel(&c.ID, &c.CreatedAt)
}

func (c *MultiplayerWGKeys) BeforeCreate(tx *gorm.DB) (err error) {
	return initWGKeysModel(&c.ID, &c.CreatedAt)
}

type WGPeer struct {
	ID        uuid.UUID `gorm:"primaryKey;->;<-:create;type:uuid;"`
	CreatedAt time.Time `gorm:"->;<-:create;"`
	PrivKey   string
	PubKey    string
	TunIP     string
}

func (c *WGPeer) BeforeCreate(tx *gorm.DB) (err error) {
	return initWGKeysModel(&c.ID, &c.CreatedAt)
}

func initWGKeysModel(id *uuid.UUID, createdAt *time.Time) error {
	newID, err := uuid.NewV4()
	if err != nil {
		return err
	}
	*id = newID
	*createdAt = time.Now()
	return nil
}
