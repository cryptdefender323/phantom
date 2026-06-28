//go:build linux

package hostuuid


import (
	"fmt"
	"os"
)

func GetUUID() string {
	uuid, err := os.ReadFile("/etc/machine-id")
	if err != nil || len(uuid) != 33 {
		uuid, err = os.ReadFile("/var/lib/dbus/machine-id")
		if err != nil || len(uuid) != 33 {
			return UUIDFromMAC()
		}
	}
	return fmt.Sprintf("%s-%s-%s-%s-%s",
		uuid[0:8],
		uuid[8:12], uuid[12:16], uuid[16:20],
		uuid[20:32])
}
