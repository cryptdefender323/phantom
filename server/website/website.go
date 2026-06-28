package website


import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"os"
	"path/filepath"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/server/assets"
	"github.com/cryptdefender3232/phantom/server/db"
)

func getWebContentDir() (string, error) {
	webContentDir := filepath.Join(assets.GetRootAppDir(), "web")
	if _, err := os.Stat(webContentDir); os.IsNotExist(err) {
		err = os.MkdirAll(webContentDir, 0700)
		if err != nil {
			return "", err
		}
	}
	return webContentDir, nil
}

func GetContent(name string, path string) (*clientpb.WebContent, error) {
	webContentDir, err := getWebContentDir()
	if err != nil {
		return nil, err
	}

	website, err := db.WebsiteByName(name, webContentDir)
	if err != nil {
		return nil, err
	}

	u, err := url.Parse(path)
	if err != nil {
		return nil, err
	}

	webContent, err := db.WebContentByIDAndPath(website.ID, u.Path, webContentDir, true)
	if err != nil {
		return nil, err
	}

	return webContent, err
}

func AddContent(name string, pbWebContent *clientpb.WebContent) error {
	var (
		err     error
		website *clientpb.Website
	)

	webContentDir, err := getWebContentDir()
	if err != nil {
		return err
	}

	if pbWebContent.WebsiteID == "" {
		website, err = db.AddWebSite(name, webContentDir)
		if err != nil {
			return err
		}
		pbWebContent.WebsiteID = website.ID
	}

	if pbWebContent.Size == 0 && len(pbWebContent.Content) > 0 {
		pbWebContent.Size = uint64(len(pbWebContent.Content))
	}
	if pbWebContent.OriginalFile == "" {
		pbWebContent.OriginalFile = filepath.Base(pbWebContent.Path)
	}

	if len(pbWebContent.Content) > 0 {
		sha := sha256.Sum256(pbWebContent.Content)
		pbWebContent.Sha256 = hex.EncodeToString(sha[:])
	}

	webContent, err := db.AddContent(pbWebContent, webContentDir)
	if err != nil {
		return err
	}

	if len(pbWebContent.Content) > 0 {
		webContentPath := filepath.Join(webContentDir, webContent.ID)
		return os.WriteFile(webContentPath, pbWebContent.Content, 0600)
	}

	return nil
}

func RemoveContent(name string, path string) error {
	webContentDir, err := getWebContentDir()
	if err != nil {
		return err
	}

	website, err := db.WebsiteByName(name, webContentDir)
	if err != nil {
		return err
	}

	content, err := db.WebContentByIDAndPath(website.ID, path, webContentDir, true)
	if err != nil {
		return err
	}

	webContentsDir, err := getWebContentDir()
	if err != nil {
		return err
	}
	err = os.Remove(filepath.Join(webContentsDir, content.ID))
	if err != nil {
		return err
	}

	err = db.RemoveContent(content.ID)
	return err
}

func Names() ([]string, error) {
	webContentsDir, err := getWebContentDir()
	if err != nil {
		return nil, err
	}

	websites, err := db.Websites(webContentsDir)
	if err != nil {
		return nil, err
	}

	names := []string{}
	for _, website := range websites {
		names = append(names, website.Name)
	}
	return names, nil
}

func MapContent(name string, eager bool) (*clientpb.Website, error) {
	webContentDir, err := getWebContentDir()
	if err != nil {
		return nil, err
	}

	website, err := db.WebsiteByName(name, webContentDir)
	if err != nil {
		return nil, err
	}

	if eager {
		eagerContents := map[string]*clientpb.WebContent{}
		for _, content := range website.Contents {
			eagerContent, err := db.WebContentByIDAndPath(website.ID, content.Path, webContentDir, true)
			if err != nil {
				continue
			}
			eagerContents[content.Path] = eagerContent
		}
		website.Contents = eagerContents
	}

	return website, nil
}

func AddWebsite(name string) (*clientpb.Website, error) {
	webContentDir, err := getWebContentDir()
	if err != nil {
		return nil, err
	}
	website, err := db.AddWebSite(name, webContentDir)
	if err != nil {
		return nil, err
	}
	return website, nil
}

func WebsiteByName(name string) (*clientpb.Website, error) {
	webContentDir, err := getWebContentDir()
	if err != nil {
		return nil, err
	}
	dbWebsite, err := db.WebsiteByName(name, webContentDir)
	if err != nil {
		return nil, err
	}
	return dbWebsite, nil
}
