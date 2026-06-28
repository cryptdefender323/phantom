package c2

import (
	"log"
	"os"

	"github.com/cryptdefender3232/phantom/client/constants"
	"github.com/cryptdefender3232/phantom/server/configs"
	"github.com/cryptdefender3232/phantom/server/db"
)

func SetupDefaultC2Profiles() {

	config, err := db.LoadHTTPC2ConfigByName(constants.DefaultC2Profile)
	if err != nil {
		log.Printf("Error:\n%s", err)
		os.Exit(-1)
	}

	if config.Name == "" {
		defaultConfig := configs.GenerateDefaultHTTPC2Config()
		err = db.SaveHTTPC2Config(defaultConfig)
		if err != nil {
			log.Printf("Error:\n%s", err)
			os.Exit(-1)
		}
	}
}
