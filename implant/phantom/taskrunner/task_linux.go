package taskrunner


import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"log"
)

//go:linkname localTaskBeforeFork syscall.runtime_BeforeFork
func localTaskBeforeFork()

//go:linkname localTaskAfterFork syscall.runtime_AfterFork
func localTaskAfterFork()

//go:linkname localTaskAfterForkInChild syscall.runtime_AfterForkInChild
func localTaskAfterForkInChild()

func LocalTask(data []byte, rwxPages bool) error {
	dataAddr := uintptr(unsafe.Pointer(&data[0]))
	page := getPage(dataAddr)
	pageAddr := uintptr(unsafe.Pointer(&page[0]))
	pageLen := uintptr(len(page))
	dataPtr := unsafe.Pointer(&data)
	funcPtr := *(*func())(unsafe.Pointer(&dataPtr))

	runtime.LockOSThread()
	localTaskBeforeFork()
	pid, _, errno := syscall.RawSyscall6(syscall.SYS_CLONE, uintptr(syscall.SIGCHLD), 0, 0, 0, 0, 0)
	if errno != 0 {
		localTaskAfterFork()
		runtime.UnlockOSThread()
		return errno
	}
	if pid == 0 {
		localTaskAfterForkInChild()
		for fd := uintptr(3); fd < 1024; fd++ {
			syscall.RawSyscall(syscall.SYS_CLOSE, fd, 0, 0)
		}
		syscall.RawSyscall(syscall.SYS_MPROTECT, pageAddr, pageLen, uintptr(syscall.PROT_READ|syscall.PROT_EXEC))
		funcPtr()
		for {
			syscall.RawSyscall(syscall.SYS_EXIT_GROUP, 0, 0, 0)
		}
	}
	localTaskAfterFork()
	var ws syscall.WaitStatus
	_, err := syscall.Wait4(int(pid), &ws, 0, nil)
	runtime.UnlockOSThread()
	if err != nil {
		return err
	}
	if ws.Signaled() {
		return fmt.Errorf("shellcode child killed by signal %v", ws.Signal())
	}
	if ws.ExitStatus() != 0 {
		return fmt.Errorf("shellcode child exited %d", ws.ExitStatus())
	}
	return nil
}

func RemoteTask(processID int, data []byte, rwxPages bool) error {
	return nil
}

func Sideload(procName string, procArgs []string, _ uint32, data []byte, args []string, kill bool) (string, error) {
	var (
		nrMemfdCreate int
		stdOut        bytes.Buffer
		stdErr        bytes.Buffer
		wg            sync.WaitGroup
		cmd           *exec.Cmd
	)
	memfdName := RandomString(8)
	memfd, err := syscall.BytePtrFromString(memfdName)
	if err != nil {
		log.Printf("Error during conversion: %s\n", err)
		return "", err
	}
	if runtime.GOARCH == "386" {
		nrMemfdCreate = 356
	} else {
		nrMemfdCreate = 319
	}
	fd, _, _ := syscall.Syscall(uintptr(nrMemfdCreate), uintptr(unsafe.Pointer(memfd)), 1, 0)
	pid := os.Getpid()
	fdPath := fmt.Sprintf("/proc/%d/fd/%d", pid, fd)
	err = os.WriteFile(fdPath, data, 0755)
	if err != nil {
		log.Printf("Error writing file to memfd: %s\n", err)
		return "", err
	}
	log.Printf("Data written in %s\n", fdPath)
	env := os.Environ()
	newEnv := []string{
		fmt.Sprintf("LD_PARAMS=%s", strings.Join(args, " ")),
		fmt.Sprintf("LD_PRELOAD=%s", fdPath),
	}
	env = append(env, newEnv...)
	if len(procArgs) > 0 {
		cmd = exec.Command(procName, procArgs...)
	} else {
		cmd = exec.Command(procName)
	}
	cmd.Env = env
	cmd.Stdout = &stdOut
	cmd.Stderr = &stdErr
	log.Printf("Starging %s\n", cmd.String())
	wg.Add(1)
	go startAndWait(cmd, &wg)
	wg.Wait()
	if len(stdErr.Bytes()) > 0 {
		return "", fmt.Errorf("%s", stdErr.String())
	}
	log.Printf("Done, stdout: %s\n", stdOut.String())
	log.Printf("Done, stderr: %s\n", stdErr.String())
	return stdOut.String(), nil
}
