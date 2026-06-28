package generate


import (
	"errors"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/server/db"
	"github.com/cryptdefender3232/phantom/server/db/models"
	"github.com/gofrs/uuid"
)

func SaveImplantProfile(pbProfile *clientpb.ImplantProfile) (*clientpb.ImplantProfile, error) {
	dbProfile, err := db.ImplantProfileByName(pbProfile.Name)
	if err != nil && !errors.Is(err, db.ErrRecordNotFound) {
		return nil, err
	}

	profile := models.ImplantProfileFromProtobuf(pbProfile)
	dbSession := db.Session()

	if errors.Is(err, db.ErrRecordNotFound) {
		err = dbSession.Create(&models.ImplantProfile{
			Name:          profile.Name,
			ImplantConfig: profile.ImplantConfig,
		}).Error
		if err != nil {
			return nil, err
		}
		dbProfile, err = db.ImplantProfileByName(profile.Name)
		if err != nil {
			return nil, err
		}
	} else {
		configID, _ := uuid.FromString(dbProfile.Config.ID)
		profile.ImplantConfig.ID = configID

		profileID, _ := uuid.FromString(dbProfile.ID)
		if profileID == uuid.Nil {
			profile.ImplantConfig.ImplantProfileID = nil
		} else {
			profile.ImplantConfig.ImplantProfileID = &profileID
		}

		for _, c2 := range dbProfile.Config.C2 {
			id, _ := uuid.FromString(c2.ID)
			err := db.DeleteC2(id)
			if err != nil {
				return nil, err
			}
		}

		err := dbSession.Save(profile.ImplantConfig).Error
		if err != nil {
			return nil, err
		}
		dbProfile = profile.ToProtobuf()
	}
	return dbProfile, err
}
