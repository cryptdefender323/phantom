package models

import (
	"time"

	"github.com/gofrs/uuid"
	"gorm.io/gorm"
)

const (
	WGIPOwnerTypeOperator = "operator"
	WGIPOwnerTypePeer     = "peer"
)

type WGIPReservation struct {
	ID        uuid.UUID `gorm:"primaryKey;->;<-:create;type:uuid;"`
	CreatedAt time.Time `gorm:"->;<-:create;"`

	TunIP     string `gorm:"uniqueIndex"`
	OwnerType string
	OwnerID   string
}

func (r *WGIPReservation) BeforeCreate(tx *gorm.DB) (err error) {
	r.ID, err = uuid.NewV4()
	if err != nil {
		return err
	}
	r.CreatedAt = time.Now()
	return nil
}
