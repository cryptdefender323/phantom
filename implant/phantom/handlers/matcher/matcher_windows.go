package matcher

import (
	"path/filepath"
	"strings"
)

func Match(pattern string, s string) (bool, error) {
	return filepath.Match(strings.ToLower(pattern), strings.ToLower(s))
}
