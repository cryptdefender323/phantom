//go:build !(linux || darwin || windows)

package hostuuid

func GetUUID() string {
	return UUIDFromMAC()
}
