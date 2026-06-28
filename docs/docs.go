package docs


import (
	"embed"
	"io/fs"
	"path"
	"strings"
)

const (
	markdownDir  = "phantom-docs/pages/docs/md"
	asciinemaDir = "phantom-docs/public/asciinema"
)

var (
	//go:embed phantom-docs/pages/docs/md
