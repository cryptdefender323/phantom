package models


import (
	"os"
	"path/filepath"
	"time"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/gofrs/uuid"
	"gorm.io/gorm"
)

type Website struct {
	ID        uuid.UUID `gorm:"primaryKey;->;<-:create;type:uuid;"`
	CreatedAt time.Time `gorm:"->;<-:create;"`

	Name string `gorm:"unique;"`

	WebContents []WebContent
}

func (w *Website) BeforeCreate(tx *gorm.DB) (err error) {
	w.ID, err = uuid.NewV4()
	if err != nil {
		return err
	}
	w.CreatedAt = time.Now()
	return nil
}

func (w *Website) ToProtobuf(webContentDir string) *clientpb.Website {
	WebContents := map[string]*clientpb.WebContent{}
	for _, webcontent := range w.WebContents {
		contents, err := os.ReadFile(filepath.Join(webContentDir, webcontent.ID.String()))
		if err != nil {
			continue
		}
		WebContents[webcontent.Path] = webcontent.ToProtobuf(&contents)
	}
	return &clientpb.Website{
		ID:       w.ID.String(),
		Name:     w.Name,
		Contents: WebContents,
	}
}

type WebContent struct {
	ID        uuid.UUID `gorm:"primaryKey;->;<-:create;type:uuid;"`
	WebsiteID uuid.UUID `gorm:"type:uuid;"`

	Path         string `gorm:"primaryKey"`
	Size         uint64
	ContentType  string
	OriginalFile string
	Sha256       string
}

func (wc *WebContent) BeforeCreate(tx *gorm.DB) (err error) {
	wc.ID, err = uuid.NewV4()
	return err
}

func (wc *WebContent) ToProtobuf(content *[]byte) *clientpb.WebContent {
	return &clientpb.WebContent{
		ID:           wc.ID.String(),
		WebsiteID:    wc.WebsiteID.String(),
		Path:         wc.Path,
		Size:         uint64(wc.Size),
		ContentType:  wc.ContentType,
		OriginalFile: wc.OriginalFile,
		Sha256:       wc.Sha256,
		Content:      *content,
	}
}

func WebContentFromProtobuf(pbWebContent *clientpb.WebContent) WebContent {
	siteUUID, _ := uuid.FromString(pbWebContent.ID)
	websiteUUID, _ := uuid.FromString(pbWebContent.WebsiteID)

	return WebContent{
		ID:           siteUUID,
		WebsiteID:    websiteUUID,
		Path:         pbWebContent.Path,
		Size:         pbWebContent.Size,
		ContentType:  pbWebContent.ContentType,
		OriginalFile: pbWebContent.OriginalFile,
		Sha256:       pbWebContent.Sha256,
	}
}
