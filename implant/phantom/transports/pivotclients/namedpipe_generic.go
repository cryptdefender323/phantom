//go:build !windows

package pivotclients


import (
	"errors"
)

func NamedPipePivotStartSession(_ string, _ *NamedPipePivotOptions) (*NetConnPivotClient, error) {
	return nil, errors.New("unsupported platform")
}
