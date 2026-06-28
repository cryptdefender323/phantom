package cryptography


import (
	"os"
)

var (
	TLSKeyLogger = newKeyLogger()
)

func newKeyLogger() *os.File {
	keyFilePath, present := os.LookupEnv("SSLKEYLOGFILE")
	if present {
		keyFile, err := os.OpenFile(keyFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
		if err != nil {
			return nil
		}
		return keyFile
	}
	return nil
}
