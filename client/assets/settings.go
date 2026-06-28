package assets


import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	settingsFileName       = "tui-settings.yaml"
	settingsLegacyFileName = "tui-settings.json"
)

const (
	PromptStyleHost         = "host"
	PromptStyleOperatorHost = "operator-host"
	PromptStyleBasic        = "basic"
	PromptStyleCustom       = "custom"
)

type ClientSettings struct {
	TableStyle        string `json:"tables" yaml:"tables"`
	AutoAdult         bool   `json:"autoadult" yaml:"autoadult"`
	BeaconAutoResults bool   `json:"beacon_autoresults" yaml:"beacon_autoresults"`
	SmallTermWidth    int    `json:"small_term_width" yaml:"small_term_width"`
	AlwaysOverflow    bool   `json:"always_overflow" yaml:"always_overflow"`
	VimMode           bool   `json:"vim_mode" yaml:"vim_mode"`
	UserConnect       bool   `json:"user_connect" yaml:"user_connect"`
	ConsoleLogs       bool   `json:"console_logs" yaml:"console_logs"`
	PromptStyle       string `json:"prompt" yaml:"prompt"`
	PromptTemplate    string `json:"prompt_template" yaml:"prompt_template"`
}

func LoadSettings() (*ClientSettings, error) {
	rootDir, _ := filepath.Abs(GetRootAppDir())
	settingsPath := filepath.Join(rootDir, settingsFileName)
	legacyPath := filepath.Join(rootDir, settingsLegacyFileName)
	settings := defaultSettings()
	migratedLegacy := false

	data, err := os.ReadFile(settingsPath)
	if err == nil {
		if err = yaml.Unmarshal(data, settings); err != nil {
			return defaultSettings(), err
		}
	} else if !os.IsNotExist(err) {
		return defaultSettings(), err
	} else if data, err = os.ReadFile(legacyPath); err == nil {
		if err = json.Unmarshal(data, settings); err != nil {
			return defaultSettings(), err
		}
		migratedLegacy = true
	} else if !os.IsNotExist(err) {
		return defaultSettings(), err
	}

	settings.PromptStyle = NormalizePromptStyle(settings.PromptStyle)
	if err := SaveSettings(settings); err != nil {
		return settings, err
	}
	if migratedLegacy {
		if err := renameLegacyConfig(legacyPath); err != nil {
			return settings, err
		}
	}
	return settings, nil
}

func NormalizePromptStyle(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case PromptStyleOperatorHost:
		return PromptStyleOperatorHost
	case PromptStyleHost:
		return PromptStyleHost
	case PromptStyleBasic:
		return PromptStyleBasic
	case PromptStyleCustom:
		return PromptStyleCustom

	case "show host":
		return PromptStyleHost
	case "show user and host":
		return PromptStyleOperatorHost
	case "show operator and host":
		return PromptStyleOperatorHost
	case "operator@host":
		return PromptStyleOperatorHost
	case "user@host":
		return PromptStyleOperatorHost

	case "":
		return PromptStyleHost
	default:
		return PromptStyleHost
	}
}

func defaultSettings() *ClientSettings {
	return &ClientSettings{
		TableStyle:        "PhantomDefault",
		AutoAdult:         false,
		BeaconAutoResults: true,
		SmallTermWidth:    170,
		AlwaysOverflow:    false,
		VimMode:           false,
		ConsoleLogs:       true,
		PromptStyle:       PromptStyleHost,
		PromptTemplate:    DefaultPromptTemplate,
	}
}

const DefaultPromptTemplate = `{{- if .IsServer -}}{{ .Styles.Bold.Render "[server]" }} {{ .Styles.Underline.Render "phantom" }}{{ .Target.Suffix }} > {{- else -}}{{- if .Host -}}{{ .Styles.BoldPrimary.Render (printf "[%s]" .Host) }} {{- end -}}{{ .Styles.Underline.Render "phantom" }}{{ .Target.Suffix }} > {{- end -}}`

func SaveSettings(settings *ClientSettings) error {
	rootDir, _ := filepath.Abs(GetRootAppDir())
	if settings == nil {
		settings = defaultSettings()
	}
	data, err := yaml.Marshal(settings)
	if err != nil {
		return err
	}
	err = os.WriteFile(filepath.Join(rootDir, settingsFileName), data, 0o600)
	return err
}
