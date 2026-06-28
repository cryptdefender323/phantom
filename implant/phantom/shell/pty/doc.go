package pty

import (
	"errors"
	"os"
)

var ErrUnsupported = errors.New("unsupported")

func Open() (pty, tty *os.File, err error) {
	return open()
}
