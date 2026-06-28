package models


import (
	"time"

	"gorm.io/gorm"
)

type KeyExHistory struct {
	Sha256    string    `gorm:"primaryKey;"`
	CreatedAt time.Time `gorm:"->;<-:create;"`
}

func (k *KeyExHistory) BeforeCreate(tx *gorm.DB) (err error) {
	k.CreatedAt = time.Now()
	return nil
}
