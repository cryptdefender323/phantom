//go:build !windows && !darwin && !linux && !freebsd && !openbsd && !dragonfly

package shell


import (

	"log"

	"context"
	"os/exec"
)

var (
	bash = []string{"/bin/bash"}
	sh   = []string{"/bin/sh"}
)

func Start(command string) error {
	cmd := exec.Command(command)
	return cmd.Start()
}

func StartInteractive(tunnelID uint64, command []string, _ bool, _, _ uint16) (*Shell, error) {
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

	return &Shell{
		ID:      tunnelID,
		Command: cmd,
		Stdout:  stdout,
		Stdin:   stdin,
		Stderr:  stderr,
		Cancel:  cancel,
	}, nil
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
