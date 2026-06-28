package models


import (
	"time"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/gofrs/uuid"
	"gorm.io/gorm"
)

type Loot struct {
	ID        uuid.UUID `gorm:"primaryKey;->;<-:create;type:uuid;"`
	CreatedAt time.Time `gorm:"->;<-:create;"`

	FileType int
	Name     string
	Size     int64

	OriginHostID uuid.UUID `gorm:"type:uuid;"`
}

func (l *Loot) ToProtobuf() *clientpb.Loot {
	return &clientpb.Loot{
		ID:             l.ID.String(),
		FileType:       clientpb.FileType(l.FileType),
		Name:           l.Name,
		Size:           l.Size,
		OriginHostUUID: l.OriginHostID.String(),
	}
}

func (l *Loot) BeforeCreate(tx *gorm.DB) (err error) {
	l.ID, err = uuid.NewV4()
	if err != nil {
		return err
	}
	l.CreatedAt = time.Now()
	return nil
}
