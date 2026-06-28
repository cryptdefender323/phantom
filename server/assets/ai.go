package assets

import (
	"os"
	"path/filepath"
)

const (
	AIDirName = "ai"

	AIAliasesDirName = "aliases"

	AIExtensionsDirName = "extensions"
)

func GetAIDir() string {
	return ensureAIDir(filepath.Join(GetRootAppDir(), AIDirName))
}

func GetAIAliasesDir() string {
	return ensureAIDir(filepath.Join(GetAIDir(), AIAliasesDirName))
}

func GetAIExtensionsDir() string {
	return ensureAIDir(filepath.Join(GetAIDir(), AIExtensionsDirName))
}

func ensureAIDir(dir string) string {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			setupLog.Fatalf("Cannot create AI data dir %s", err)
		}
	}
	return dir
}
