//go:build !windows

package transports


import (
	"errors"
	"net/url"
)

func namedPipeConnect(_ *url.URL) (*Connection, error) {
	return nil, errors.New("{{if .Config.Debug}}Named pipe not supported{{end}}")
}
