package models


import (
	"time"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/gofrs/uuid"
	"gorm.io/gorm"
)

type DNSCanary struct {
	ID        uuid.UUID `gorm:"primaryKey;->;<-:create;type:uuid;"`
	CreatedAt time.Time `gorm:"->;<-:create;"`

	ImplantName   string
	Domain        string
	Triggered     bool
	FirstTrigger  time.Time
	LatestTrigger time.Time
	Count         uint32
}

func (c *DNSCanary) BeforeCreate(tx *gorm.DB) (err error) {
	c.ID, err = uuid.NewV4()
	if err != nil {
		return err
	}
	c.CreatedAt = time.Now()
	return nil
}

func (c *DNSCanary) ToProtobuf() *clientpb.DNSCanary {
	return &clientpb.DNSCanary{
		ImplantName:    c.ImplantName,
		Domain:         c.Domain,
		Triggered:      c.Triggered,
		FirstTriggered: c.FirstTrigger.Format(time.RFC1123),
		LatestTrigger:  c.LatestTrigger.Format(time.RFC1123),
		Count:          c.Count,
	}
}

func DNSCanaryFromProtobuf(m *clientpb.DNSCanary) DNSCanary {
	uuid, _ := uuid.FromString(m.ID)
	firstTrigger, _ := time.Parse(time.RFC1123, m.FirstTriggered)
	latestTrigger, _ := time.Parse(time.RFC1123, m.LatestTrigger)
	return DNSCanary{
		ID:            uuid,
		ImplantName:   m.ImplantName,
		Domain:        m.Domain,
		Triggered:     m.Triggered,
		FirstTrigger:  firstTrigger,
		LatestTrigger: latestTrigger,
		Count:         m.Count,
	}
}
