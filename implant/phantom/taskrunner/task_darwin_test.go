//go:build darwin

package taskrunner


import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

const localTaskHelperEnv = "PHANTOM_LOCALTASK_HELPER"
const localTaskSentinel = "PARENT_ALIVE_AFTER_LOCALTASK"

var exitShellcodeDarwinAmd64 = []byte{0xb8, 0x01, 0x00, 0x00, 0x02, 0x31, 0xff, 0x0f, 0x05}

var exit42ShellcodeDarwinAmd64 = []byte{0xb8, 0x01, 0x00, 0x00, 0x02, 0xbf, 0x2a, 0x00, 0x00, 0x00, 0x0f, 0x05}

var exitShellcodeDarwinArm64Words = [3]uint32{0xd2800000, 0xd2800030, 0xd4001001}

var exit42ShellcodeDarwinArm64Words = [3]uint32{0xd2800540, 0xd2800030, 0xd4001001}

func asBytes[T any](words *T) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(words)), unsafe.Sizeof(*words))
}

func exitShellcode() []byte {
	switch runtime.GOARCH {
	case "amd64":
		return exitShellcodeDarwinAmd64
	case "arm64":
		return asBytes(&exitShellcodeDarwinArm64Words)
	}
	return nil
}

func exit42Shellcode() []byte {
	switch runtime.GOARCH {
	case "amd64":
		return exit42ShellcodeDarwinAmd64
	case "arm64":
		return asBytes(&exit42ShellcodeDarwinArm64Words)
	}
	return nil
}

func TestMain(m *testing.M) {
	switch os.Getenv(localTaskHelperEnv) {
	case "exit0":
		_ = LocalTask(exitShellcode(), false)
		time.Sleep(500 * time.Millisecond)
		fmt.Println(localTaskSentinel)
		os.Exit(0)
	case "exit42":
		err := LocalTask(exit42Shellcode(), false)
		if err != nil {
			fmt.Printf("LOCALTASK_ERR=%s\n", err.Error())
		} else {
			fmt.Println("LOCALTASK_ERR=<nil>")
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func runHelper(t *testing.T, mode string) []byte {
	t.Helper()
	if exitShellcode() == nil {
		t.Skipf("no exit shellcode for GOARCH=%s", runtime.GOARCH)
	}
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), localTaskHelperEnv+"="+mode)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("helper subprocess (%s) exited abnormally: %v\noutput: %s", mode, err, out)
	}
	return out
}

func TestLocalTask_ParentSurvives(t *testing.T) {
	out := runHelper(t, "exit0")
	if !bytes.Contains(out, []byte(localTaskSentinel)) {
		t.Fatalf("expected sentinel %q in helper output:\n%s", localTaskSentinel, out)
	}
}

func TestLocalTask_ReportsChildFailure(t *testing.T) {
	out := runHelper(t, "exit42")
	if bytes.Contains(out, []byte("LOCALTASK_ERR=shellcode child exited 42")) {
		return
	}
	if bytes.Contains(out, []byte("LOCALTASK_ERR=shellcode child killed by signal")) {
		return
	}
	t.Fatalf("expected LOCALTASK_ERR for exit-42 or signal kill:\n%s", out)
}
