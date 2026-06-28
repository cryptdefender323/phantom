package assets


import (
	"encoding/json"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	ArmoryConfigFileName = "armories.json"
	DefaultArmoryName    = "Default"
)

var (
	DefaultArmoryPublicKey string
	DefaultArmoryRepoURL string

	DefaultArmoryConfig = &ArmoryConfig{
		PublicKey: DefaultArmoryPublicKey,
		RepoURL:   DefaultArmoryRepoURL,
		Name:      DefaultArmoryName,
		Enabled:   true,
	}
)

type ArmoryConfig struct {
	PublicKey        string `json:"public_key"`
	RepoURL          string `json:"repo_url"`
	Authorization    string `json:"authorization"`
	AuthorizationCmd string `json:"authorization_cmd"`
	Name             string `json:"name"`
	Enabled          bool   `json:"enabled"`
}

func RefreshArmoryAuthorization(armories []*ArmoryConfig) {
	for _, armoryConfig := range armories {
		if armoryConfig.AuthorizationCmd != "" {
			armoryConfig.Authorization = executeAuthorizationCmd(armoryConfig)
		}
	}
}

func GetArmoriesConfig() []*ArmoryConfig {
	armoryConfigPath := filepath.Join(GetRootAppDir(), ArmoryConfigFileName)
	if _, err := os.Stat(armoryConfigPath); os.IsNotExist(err) {
		return []*ArmoryConfig{DefaultArmoryConfig}
	}
	data, err := os.ReadFile(armoryConfigPath)
	if err != nil {
		return []*ArmoryConfig{DefaultArmoryConfig}
	}
	var armoryConfigsFromFile []*ArmoryConfig
	var armoryConfigs []*ArmoryConfig
	err = json.Unmarshal(data, &armoryConfigsFromFile)
	if err != nil {
		return []*ArmoryConfig{DefaultArmoryConfig}
	}

	defaultArmorySpecified := false

	for _, config := range armoryConfigsFromFile {
		if config.Name == DefaultArmoryName {
			defaultArmorySpecified = true
			continue
		} else {
			armoryConfigs = append(armoryConfigs, config)
		}
	}
	if defaultArmorySpecified {
		armoryConfigs = append(armoryConfigs, DefaultArmoryConfig)
	}
	RefreshArmoryAuthorization(armoryConfigs)

	return armoryConfigs
}

func SaveArmoriesConfig(armories []*ArmoryConfig) error {
	configData, err := json.Marshal(armories)
	if err != nil {
		return err
	}
	armoryConfigPath := filepath.Join(GetRootAppDir(), ArmoryConfigFileName)
	err = os.WriteFile(armoryConfigPath, configData, 0640)
	if err != nil {
		return err
	}
	return nil
}

func executeAuthorizationCmd(armoryConfig *ArmoryConfig) string {
	if armoryConfig.AuthorizationCmd == "" {
		return ""
	}
	out, err := exec.Command(armoryConfig.AuthorizationCmd).CombinedOutput()
	if err != nil {
		log.Printf("Failed to execute authorization_cmd '%s': %v", armoryConfig.AuthorizationCmd, err)
		return ""
	}
	return string(out)
}
