//go:build 386 || amd64 || arm64

package limits


import (
	"log"
	"os"
	"syscall"

	"unsafe"
)


func isDomainJoined() (bool, error) {
	var domain *uint16
	var status uint32
	err := syscall.NetGetJoinInformation(nil, &domain, &status)
	if err != nil {
		return false, err
	}
	syscall.NetApiBufferFree((*byte)(unsafe.Pointer(domain)))
	return status == syscall.NetSetupDomainName, nil
}


func PlatformLimits() {
	kernel32 := syscall.MustLoadDLL("kernel32.dll")
	isDebuggerPresent := kernel32.MustFindProc("IsDebuggerPresent")
	var nargs uintptr = 0
	ret, _, _ := isDebuggerPresent.Call(nargs)
	log.Printf("IsDebuggerPresent = %#v\n", int32(ret))
	if int32(ret) != 0 {
		os.Exit(1)
	}
}
