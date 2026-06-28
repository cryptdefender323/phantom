package shell


import (
	"context"
	"io"
	"os"
	"os/exec"
)

type Shell struct {
	ID      uint64
	Command *exec.Cmd
	Stdout  io.ReadCloser
	Stdin   io.WriteCloser
	Stderr  io.ReadCloser
	Cancel  context.CancelFunc
}

func (s *Shell) Start() error {
	return s.Command.Start()
}

func (s *Shell) Wait() error {
	return s.Command.Wait()
}

func (s *Shell) Stop() {
	if s.Cancel != nil {
		s.Cancel()
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	if err == nil {
		return true
	}
	if os.IsNotExist(err) {
		return false
	}
	return true
}
