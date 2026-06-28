package soloader

import (
	"github.com/cryptdefender3232/malasada"
)

func ConvertSharedObject(soPath string, exportName string, compress bool) ([]byte, error) {
	return malasada.ConvertSharedObject(soPath, exportName, compress)
}
