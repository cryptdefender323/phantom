package models


import (
	"time"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/gofrs/uuid"
	"gorm.io/gorm"
)

type ResourceID struct {
	ID        uuid.UUID `gorm:"primaryKey;->;<-:create;type:uuid;"`
	CreatedAt time.Time `gorm:"->;<-:create;"`

	Type  string
	Name  string
	Value uint64
}

func (h *ResourceID) BeforeCreate(tx *gorm.DB) (err error) {
	h.ID, err = uuid.NewV4()
	if err != nil {
		return err
	}
	h.CreatedAt = time.Now()
	return nil
}

func (rid *ResourceID) ToProtobuf() *clientpb.ResourceID {
	return &clientpb.ResourceID{
		ID:    rid.ID.String(),
		Type:  rid.Type,
		Name:  rid.Name,
		Value: rid.Value,
	}
}
