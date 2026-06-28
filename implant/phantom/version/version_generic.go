//go:build !darwin && !linux && !(windows && (amd64 || 386))

package version


func GetVersion() string {
	return ""
}
