//go:build linux

package version


import (
	"bytes"
	"log"

	"golang.org/x/sys/unix"
)

func linuxNullTerminatedString(input []byte) string {
	if index := bytes.IndexByte(input, 0); index >= 0 {
		input = input[:index]
	}
	return string(input)
}

func GetVersion() string {
	osRelease := readLinuxOSRelease()
	var uname unix.Utsname
	if err := unix.Uname(&uname); err != nil {
		log.Printf("error getting OS version: %v", err)
		return osRelease
	}

	return formatLinuxDetailedVersion(osRelease, linuxVersionInfo{
		Sysname: linuxNullTerminatedString(uname.Sysname[:]),
		Release: linuxNullTerminatedString(uname.Release[:]),
		Version: linuxNullTerminatedString(uname.Version[:]),
		Machine: linuxNullTerminatedString(uname.Machine[:]),
	})
}
