//go:build darwin || linux || freebsd || openbsd || dragonfly

package shell


import (
	"log"

	"context"
	"os"
	"os/exec"
	"sync"
	"syscall"

	"github.com/cryptdefender3232/phantom/implant/phantom/shell/pty"
)

var (
	bash = []string{"/bin/bash"}
	sh   = []string{"/bin/sh"}
)

func Start(command string) error {
	cmd := exec.Command(command)
	return cmd.Start()
}

func StartInteractive(tunnelID uint64, command []string, enablePty bool, rows, cols uint16) (*Shell, error) {
	if enablePty {
		return ptyShell(tunnelID, command, rows, cols)
	}
	return pipedShell(tunnelID, command)
}

func pipedShell(tunnelID uint64, command []string) (*Shell, error) {
	log.Printf("[shell] %s", command)

	ctx, cancel := context.WithCancel(context.Background())

	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		log.Printf("[shell] stdin pipe failed\n")
		cancel()
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		log.Printf("[shell] stdout pipe failed\n")
		cancel()
		return nil, err
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		log.Printf("[shell] stderr pipe failed\n")
		cancel()
		return nil, err
	}

	err = cmd.Start()

	return &Shell{
		ID:      tunnelID,
		Command: cmd,
		Stdout:  stdout,
		Stdin:   stdin,
		Stderr:  stderr,
		Cancel:  cancel,
	}, err
}

func ptyShell(tunnelID uint64, command []string, rows, cols uint16) (*Shell, error) {
	log.Printf("[ptmx] %s", command)

	ctx, cancel := context.WithCancel(context.Background())

	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	ptyFile, ttyFile, err := pty.Open()
	if err != nil {
		log.Printf("[term] %v, falling back to piped shell...", err)
		cancel()
		return pipedShell(tunnelID, command)
	}

	ttyPath := ttyFile.Name()

	if rows > 0 && cols > 0 {
		sz := &pty.Winsize{Rows: rows, Cols: cols}
		_ = pty.Setsize(ttyFile, sz)
		_ = pty.Setsize(ptyFile, sz)
	}

	cmd.Stdout = ttyFile
	cmd.Stdin = ttyFile
	cmd.Stderr = ttyFile
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setctty = true
	cmd.SysProcAttr.Setsid = true
	err = cmd.Start()
	if err != nil {
		ptyFile.Close()
		ttyFile.Close()
		log.Printf("[term] %v, falling back to piped shell...", err)
		cancel()
		return pipedShell(tunnelID, command)
	}

	term := &ptyRWC{
		pty: ptyFile,
		tty: ttyPath,
	}
	_ = ttyFile.Close()

	return &Shell{
		ID:      tunnelID,
		Command: cmd,
		Stdout:  term,
		Stdin:   term,
		Cancel:  cancel,
	}, err
}

type ptyRWC struct {
	pty *os.File
	tty string

	closeOnce sync.Once
}

func (p *ptyRWC) Read(b []byte) (int, error) {
	return p.pty.Read(b)
}

func (p *ptyRWC) Write(b []byte) (int, error) {
	return p.pty.Write(b)
}

func (p *ptyRWC) Close() error {
	var retErr error
	p.closeOnce.Do(func() {
		if p.pty != nil {
			retErr = p.pty.Close()
		}
	})
	return retErr
}

func (p *ptyRWC) Resize(rows, cols uint32) error {
	if rows > 0xffff {
		rows = 0xffff
	}
	if cols > 0xffff {
		cols = 0xffff
	}
	if rows == 0 || cols == 0 {
		return nil
	}

	sz := &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)}
	errTTY := error(nil)
	if p.tty != "" {
		ttyFile, err := os.OpenFile(p.tty, os.O_RDWR|syscall.O_NOCTTY, 0)
		if err != nil {
			errTTY = err
		} else {
			errTTY = pty.Setsize(ttyFile, sz)
			_ = ttyFile.Close()
		}
	}
	errPTY := error(nil)
	if p.pty != nil {
		errPTY = pty.Setsize(p.pty, sz)
	}
	if errTTY == nil || errPTY == nil {
		return nil
	}
	if errTTY != nil {
		return errTTY
	}
	return errPTY
}

func GetSystemShellPath(path string) []string {
	if exists(path) {
		return []string{path}
	}
	if exists(bash[0]) {
		return bash
	}
	return sh
}
