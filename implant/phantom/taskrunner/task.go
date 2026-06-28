package taskrunner


import (
	"os/exec"
	"sync"
	"syscall"
	"unsafe"

	"github.com/cryptdefender3232/phantom/implant/phantom/util"
)


func stringWithCharset(length int, charset string) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[util.Intn(len(charset))]
	}
	return string(b)
}

func RandomString(length int) string {
	charset := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	return stringWithCharset(length, charset)
}

func startAndWait(cmd *exec.Cmd, wg *sync.WaitGroup) {
	cmd.Start()
	cmd.Wait()
	wg.Done()
}

func getPage(p uintptr) []byte {
	return (*(*[0xFFFFFF]byte)(unsafe.Pointer(p & ^uintptr(syscall.Getpagesize()-1))))[:syscall.Getpagesize()]
}
