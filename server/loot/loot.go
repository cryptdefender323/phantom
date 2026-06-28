package loot


import (
	"errors"
	"os"
	"path/filepath"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/server/assets"
)

const (
	MaxLootSize = 2 * 1024 * 1024 * 1024
)

type LootBackend interface {
	Add(*clientpb.Loot) (*clientpb.Loot, error)
	Rm(string) error
	Update(*clientpb.Loot) (*clientpb.Loot, error)
	GetContent(string, bool) (*clientpb.Loot, error)
	All() *clientpb.AllLoot
}

type LootStore struct {
	backend LootBackend
}

func (l *LootStore) Add(lootReq *clientpb.Loot) (*clientpb.Loot, error) {
	if lootReq.File != nil && MaxLootSize < len(lootReq.File.Data) {
		return nil, errors.New("max loot size exceeded")
	}
	loot, err := l.backend.Add(lootReq)
	if err != nil {
		return nil, err
	}
	return loot, nil
}

func (l *LootStore) Update(lootReq *clientpb.Loot) (*clientpb.Loot, error) {
	loot, err := l.backend.Update(lootReq)
	if err != nil {
		return nil, err
	}
	return loot, nil
}

func (l *LootStore) Rm(lootID string) error {
	err := l.backend.Rm(lootID)
	if err != nil {
		return err
	}
	return nil
}

func (l *LootStore) GetContent(lootID string, eager bool) (*clientpb.Loot, error) {
	return l.backend.GetContent(lootID, eager)
}

func (l *LootStore) All() *clientpb.AllLoot {
	return l.backend.All()
}

func GetLootStore() *LootStore {
	return &LootStore{
		backend: &LocalBackend{
			LocalFileDir: GetLootDir(),
		},
	}
}

func GetLootDir() string {
	lootDir := filepath.Join(assets.GetRootAppDir(), "loot")
	if _, err := os.Stat(lootDir); os.IsNotExist(err) {
		err = os.MkdirAll(lootDir, 0700)
		if err != nil {
			panic(err.Error())
		}
	}
	return lootDir
}
