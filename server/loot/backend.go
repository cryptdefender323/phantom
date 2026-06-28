package loot


import (
	"errors"
	"os"
	"path/filepath"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/server/db"
	"github.com/cryptdefender3232/phantom/server/db/models"
	"github.com/cryptdefender3232/phantom/server/log"
	"github.com/gofrs/uuid"
	"google.golang.org/protobuf/proto"
)

var (
	ErrInvalidLootID = errors.New("invalid loot id")
	ErrLootNotFound = errors.New("loot not found")

	lootLog = log.NamedLogger("loot", "backend")
)

type LocalBackend struct {
	LocalFileDir string
}

func (l *LocalBackend) Add(loot *clientpb.Loot) (*clientpb.Loot, error) {
	host, err := db.HostByHostUUID(loot.OriginHostUUID)
	var hostID uuid.UUID
	if err != nil {
		lootLog.Warnf("Failed to find host %s for loot %s", loot.OriginHostUUID, loot.ID)
		hostID = uuid.Nil
	} else {
		hostID = host.HostUUID
	}
	dbLoot := &models.Loot{
		Name:         loot.GetName(),
		FileType:     int(loot.GetFileType()),
		Size:         int64(len(loot.File.Data)),
		OriginHostID: hostID,
	}
	dbSession := db.Session()
	err = dbSession.Create(dbLoot).Error
	if err != nil {
		return nil, err
	}

	if loot.File != nil {
		lootLocalFile := filepath.Join(l.LocalFileDir, dbLoot.ID.String())
		data, err := proto.Marshal(loot.File)
		if err != nil {
			return nil, err
		}
		err = os.WriteFile(lootLocalFile, data, 0600)
		if err != nil {
			return nil, err
		}
	}

	loot, err = l.GetContent(dbLoot.ID.String(), false)
	if loot.File != nil {
		loot.File.Data = nil
	}
	return loot, err
}

func (l *LocalBackend) Update(lootReq *clientpb.Loot) (*clientpb.Loot, error) {
	dbSession := db.Session()
	lootUUID, err := uuid.FromString(lootReq.ID)
	if err != nil {
		return nil, ErrInvalidLootID
	}
	dbLoot := &models.Loot{}
	result := dbSession.Where(&models.Loot{ID: lootUUID}).First(dbLoot)
	if errors.Is(result.Error, db.ErrRecordNotFound) {
		return nil, ErrLootNotFound
	}

	if dbLoot.Name != lootReq.Name {
		err = dbSession.Model(&dbLoot).Update("Name", lootReq.Name).Error
		if err != nil {
			return nil, err
		}
	}

	return l.GetContent(lootReq.ID, false)
}

func (l *LocalBackend) Rm(lootID string) error {
	dbSession := db.Session()
	lootUUID, err := uuid.FromString(lootID)
	if err != nil {
		return ErrInvalidLootID
	}
	dbLoot := &models.Loot{}
	result := dbSession.Where(&models.Loot{ID: lootUUID}).First(dbLoot)
	if errors.Is(result.Error, db.ErrRecordNotFound) {
		return ErrLootNotFound
	}

	lootLocalFile := filepath.Join(l.LocalFileDir, dbLoot.ID.String())
	if _, err := os.Stat(lootLocalFile); !os.IsNotExist(err) {
		err = os.Remove(lootLocalFile)
		if err != nil {
			lootLog.Error(err)
		}
	}

	result = dbSession.Delete(&dbLoot)
	return result.Error
}

func (l *LocalBackend) GetContent(lootID string, eager bool) (*clientpb.Loot, error) {
	dbSession := db.Session()
	lootUUID, err := uuid.FromString(lootID)
	if err != nil {
		return nil, ErrInvalidLootID
	}
	dbLoot := &models.Loot{}
	result := dbSession.Where(&models.Loot{ID: lootUUID}).First(dbLoot)
	if errors.Is(result.Error, db.ErrRecordNotFound) {
		return nil, ErrLootNotFound
	}

	loot := dbLoot.ToProtobuf()

	lootLocalFile := filepath.Join(l.LocalFileDir, dbLoot.ID.String())
	if _, err := os.Stat(lootLocalFile); !os.IsNotExist(err) {
		data, err := os.ReadFile(lootLocalFile)
		if err != nil {
			return nil, err
		}
		loot.File = &commonpb.File{}
		err = proto.Unmarshal(data, loot.File)
		if err != nil {
			return nil, err
		}
	}

	return loot, nil
}

func (l *LocalBackend) All() *clientpb.AllLoot {
	dbSession := db.Session()
	allDBLoot := []*models.Loot{}
	result := dbSession.Where(&models.Loot{}).Find(&allDBLoot)
	if result.Error != nil {
		lootLog.Error(result.Error)
		return nil
	}
	all := &clientpb.AllLoot{Loot: []*clientpb.Loot{}}
	for _, dbLoot := range allDBLoot {
		loot, err := l.GetContent(dbLoot.ID.String(), false)
		if err != nil {
			lootLog.Error(err)
			continue
		}
		if loot.File != nil {
			loot.File.Data = nil
		}
		all.Loot = append(all.Loot, loot)
	}
	return all
}
