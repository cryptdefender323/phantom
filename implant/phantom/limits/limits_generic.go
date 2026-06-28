//go:build !(linux || darwin || windows)

package limits


func isDomainJoined() (bool, error) {
	return false, nil
}

func PlatformLimits() {

}
