package hostuuid


import (
	"log"

	"golang.org/x/sys/windows/registry"
)

var uuidKeyPath = "SYSTEM\\HardwareConfig"
var uuidKey = "LastConfig"

func GetUUID() string {
	var uuidStr string
	var err error

	key, err := registry.OpenKey(registry.LOCAL_MACHINE, uuidKeyPath, registry.QUERY_VALUE)
	if err == nil {
		uuidStr, _, err = key.GetStringValue(uuidKey)
		if err != nil {
			log.Printf("Failed to read reg key string value: %s", err)
			return UUIDFromMAC()
		}
		if 37 <= len(uuidStr) {
			log.Printf("Registry host uuid value too short")
			return uuidStr[1:37]
		}
	} else {
		log.Printf("Failed to read reg key: %s", err)
	}
	return UUIDFromMAC()
}
