package evasion


import (
	"syscall"
)

func directSyscall(ssn uintptr, args ...uintptr) (uintptr, uintptr, error) {
	var a [15]uintptr
	copy(a[:], args)

	r1, r2, errno := syscall.Syscall15(
		ssn,
		uintptr(len(args)),
		a[0], a[1], a[2], a[3], a[4],
		a[5], a[6], a[7], a[8], a[9],
		a[10], a[11], a[12], a[13], a[14],
	)

	var err error
	if errno != 0 {
		err = errno
	}
	return r1, r2, err
}
