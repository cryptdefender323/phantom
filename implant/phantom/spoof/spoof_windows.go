//go:build windows

package spoof


import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"

	"log"
)

func SpoofParent(ppid uint32, cmd *exec.Cmd) error {
	parentHandle, err := windows.OpenProcess(windows.PROCESS_CREATE_PROCESS|windows.PROCESS_DUP_HANDLE|windows.PROCESS_QUERY_INFORMATION, false, ppid)
	if err != nil {
		log.Printf("OpenProcess failed: %v\n", err)
		return err
	}
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &windows.SysProcAttr{}
	}
	cmd.SysProcAttr.ParentProcess = syscall.Handle(parentHandle)
	return nil
}
