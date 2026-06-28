package certs


import (
	"os"
	"path/filepath"

	"github.com/cryptdefender3232/phantom/server/assets"
	"github.com/cryptdefender3232/phantom/server/log"
	"golang.org/x/crypto/acme/autocert"
)

const (
	ACMEDirName = "acme"
)

var (
	acmeLog = log.NamedLogger("certs", "acme")
)

func GetACMEDir() string {
	certDir := getCertDir()
	baseDir := certDir
	if fi, err := os.Stat(certDir); err != nil || !fi.IsDir() {
		baseDir = assets.GetRootAppDir()
	}
	acmePath := filepath.Join(baseDir, ACMEDirName)
	if _, err := os.Stat(acmePath); os.IsNotExist(err) {
		acmeLog.Infof("[mkdir] %s", acmePath)
		os.MkdirAll(acmePath, 0700)
	}
	return acmePath
}

func GetACMEManager(domain string) *autocert.Manager {
	acmeDir := GetACMEDir()
	return &autocert.Manager{
		Cache:  autocert.DirCache(acmeDir),
		Prompt: autocert.AcceptTOS,
	}
}
