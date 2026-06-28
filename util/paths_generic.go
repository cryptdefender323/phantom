//go:build !windows

package util

import "path/filepath"

func ResolvePath(in string) string {
	return filepath.Clean("/" + in)
}
