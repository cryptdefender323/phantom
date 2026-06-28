//go:build !windows

package matcher

import "path/filepath"

func Match(pattern string, s string) (bool, error) {
	return filepath.Match(pattern, s)
}
