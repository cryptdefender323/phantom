//go:build !((linux && (386 || amd64)) || (darwin && (amd64 || arm64)) || (windows && amd64))

package handlers


import (
	"errors"
)

func screenshotHandler(data []byte, resp RPCResponse) {
	resp([]byte{}, errors.New("unsupported platform"))
}
