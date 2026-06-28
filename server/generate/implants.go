package generate


import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/server/assets"
	"github.com/cryptdefender3232/phantom/server/db"
	"github.com/cryptdefender3232/phantom/server/db/models"
	"github.com/cryptdefender3232/phantom/server/encoders"
	"github.com/cryptdefender3232/phantom/server/log"
	"github.com/cryptdefender3232/phantom/server/watchtower"
	"github.com/gofrs/uuid"
	"google.golang.org/protobuf/proto"
	"gorm.io/gorm/clause"
)

var (
	storageLog = log.NamedLogger("generate", "storage")

	ErrImplantBuildFileNotFound = errors.New("implant build file not found")
)

func getBuildsDir() (string, error) {
	buildsDir := filepath.Join(assets.GetRootAppDir(), "builds")
	storageLog.Debugf("Builds dir: %s", buildsDir)
	if _, err := os.Stat(buildsDir); os.IsNotExist(err) {
		err = os.MkdirAll(buildsDir, 0700)
		if err != nil {
			return "", err
		}
	}
	return buildsDir, nil
}

func ImplantConfigSave(config *clientpb.ImplantConfig) (*clientpb.ImplantConfig, error) {

	dbConfig, err := db.ImplantConfigByID(config.ID)
	if err != nil && !errors.Is(err, db.ErrRecordNotFound) {
		return nil, err
	}

	modelConfig := models.ImplantConfigFromProtobuf(config)
	dbSession := db.Session()
	if errors.Is(err, db.ErrRecordNotFound) {
		err = dbSession.Clauses(clause.OnConflict{
			UpdateAll: true,
		}).Create(modelConfig).Error

	} else {
		id, _ := uuid.FromString(dbConfig.ImplantProfileID)
		if id == uuid.Nil {
			modelConfig.ImplantProfileID = nil
		} else {
			modelConfig.ImplantProfileID = &id
		}

		tempC2 := modelConfig.C2
		modelConfig.C2 = nil
		err = dbSession.Save(modelConfig).Error
		modelConfig.C2 = tempC2
	}

	return modelConfig.ToProtobuf(), err
}

func ImplantBuildSave(build *clientpb.ImplantBuild, config *clientpb.ImplantConfig, fPath string) error {
	rootAppDir, _ := filepath.Abs(assets.GetRootAppDir())
	fPath, _ = filepath.Abs(fPath)
	if !strings.HasPrefix(fPath, rootAppDir) {
		return fmt.Errorf("invalid path '%s' is not a subdirectory of '%s'", fPath, rootAppDir)
	}

	data, err := os.ReadFile(fPath)
	if err != nil {
		return err
	}
	md5Hash, sha1Hash, sha256Hash := computeHashes(data)
	buildsDir, err := getBuildsDir()
	if err != nil {
		return err
	}

	implantID := uint64(encoders.GetRandomID())
	err = db.SaveResourceID(&clientpb.ResourceID{
		Type:  "",
		Value: implantID,
		Name:  build.Name,
	})
	if err != nil {
		return err
	}

	build.ImplantID = implantID
	build.MD5 = md5Hash
	build.SHA1 = sha1Hash
	build.SHA256 = sha256Hash

	config, err = db.SaveImplantConfig(config)
	if err != nil {
		return err
	}

	build.ImplantConfigID = config.ID
	implantBuild, err := db.SaveImplantBuild(build)
	if err != nil {
		return err
	}
	overwriteImplantBuild(build, implantBuild)

	watchtower.AddImplantToWatchlist(implantBuild)
	storageLog.Infof("%s -> %s", implantBuild.ID, implantBuild.Name)
	return os.WriteFile(filepath.Join(buildsDir, implantBuild.ID), data, 0600)
}

func ImplantBuildUpdateFile(build *clientpb.ImplantBuild, data []byte) error {
	if build == nil {
		return errors.New("nil implant build")
	}
	if build.ID == "" {
		return errors.New("missing implant build id")
	}

	md5Hash, sha1Hash, sha256Hash := computeHashes(data)
	build.MD5 = md5Hash
	build.SHA1 = sha1Hash
	build.SHA256 = sha256Hash

	updatedBuild, err := db.SaveImplantBuild(build)
	if err != nil {
		return err
	}
	overwriteImplantBuild(build, updatedBuild)

	buildsDir, err := getBuildsDir()
	if err != nil {
		return err
	}

	watchtower.AddImplantToWatchlist(build)
	storageLog.Infof("updated build %s (%s)", build.ID, build.Name)
	return os.WriteFile(filepath.Join(buildsDir, build.ID), data, 0600)
}

func overwriteImplantBuild(dst *clientpb.ImplantBuild, src *clientpb.ImplantBuild) {
	if dst == nil || src == nil {
		return
	}
	proto.Reset(dst)
	proto.Merge(dst, src)
}

func SaveStage(build *clientpb.ImplantBuild, config *clientpb.ImplantConfig, stage2 []byte, stageType string) error {
	md5Hash, sha1Hash, sha256Hash := computeHashes(stage2)
	buildsDir, err := getBuildsDir()
	if err != nil {
		return err
	}

	implantID := uint64(encoders.GetRandomID())
	err = db.SaveResourceID(&clientpb.ResourceID{
		Type:  stageType,
		Value: implantID,
		Name:  build.Name,
	})
	if err != nil {
		return err
	}

	build.ImplantID = implantID
	build.MD5 = md5Hash
	build.SHA1 = sha1Hash
	build.SHA256 = sha256Hash

	config, err = db.SaveImplantConfig(config)
	if err != nil {
		return err
	}

	build.ImplantConfigID = config.ID
	implantBuild, err := db.SaveImplantBuild(build)
	if err != nil {
		return err
	}

	watchtower.AddImplantToWatchlist(implantBuild)
	storageLog.Infof("%s -> %s", implantBuild.ID, implantBuild.Name)
	return os.WriteFile(filepath.Join(buildsDir, implantBuild.ID), stage2, 0600)
}

func computeHashes(data []byte) (string, string, string) {
	md5Sum := md5.Sum(data)
	md5Hash := hex.EncodeToString(md5Sum[:])
	sha1Sum := sha1.Sum(data)
	sha1Hash := hex.EncodeToString(sha1Sum[:])
	sha256Sum := sha256.Sum256(data)
	sha256Hash := hex.EncodeToString(sha256Sum[:])
	return md5Hash, sha1Hash, sha256Hash
}

func ImplantFileFromBuild(build *clientpb.ImplantBuild) ([]byte, error) {
	buildsDir, err := getBuildsDir()
	if err != nil {
		return nil, err
	}
	buildFilePath := path.Join(buildsDir, build.ID)
	if _, err := os.Stat(buildFilePath); os.IsNotExist(err) {
		return nil, ErrImplantBuildFileNotFound
	}
	return os.ReadFile(buildFilePath)
}

func ImplantFileDelete(build *clientpb.ImplantBuild) error {
	buildsDir, err := getBuildsDir()
	if err != nil {
		return err
	}
	buildFilePath := filepath.Join(buildsDir, build.ID)
	if _, err := os.Stat(buildFilePath); os.IsNotExist(err) {
		return ErrImplantBuildFileNotFound
	}
	return os.Remove(buildFilePath)
}
