package encoders


import (
	"crypto/rand"
	"embed"
	"encoding/binary"
	"errors"
	"strconv"
	"strings"

	"github.com/cryptdefender3232/phantom/implant/phantom/util"

	"log"

	"path"

	"github.com/cryptdefender3232/phantom/implant/phantom/encoders/traffic"
)

var (
	EncoderModulus = uint64(65537)
	MaxN           = uint64(9999999)

	Base32EncoderID, _  = strconv.ParseUint(`{{.Encoders.Base32EncoderID}}`, 10, 64)
	Base58EncoderID, _  = strconv.ParseUint(`{{.Encoders.Base58EncoderID}}`, 10, 64)
	Base64EncoderID, _  = strconv.ParseUint(`{{.Encoders.Base64EncoderID}}`, 10, 64)
	EnglishEncoderID, _ = strconv.ParseUint(`{{.Encoders.EnglishEncoderID}}`, 10, 64)
	GzipEncoderID, _    = strconv.ParseUint(`{{.Encoders.GzipEncoderID}}`, 10, 64)
	HexEncoderID, _     = strconv.ParseUint(`{{.Encoders.HexEncoderID}}`, 10, 64)
	PNGEncoderID, _     = strconv.ParseUint(`{{.Encoders.PNGEncoderID}}`, 10, 64)
)

func init() {
	err := loadWasmEncodersFromAssets()
	if err != nil {
		log.Printf("Failed to load WASM encoders: %v", err)
		return
	}
	err = loadEnglishDictionaryFromAssets()
	if err != nil {
		log.Printf("Failed to load english dictionary: %v", err)
		return
	}
}

var (
	//go:embed assets
