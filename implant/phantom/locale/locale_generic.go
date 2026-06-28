//go:build !darwin && !windows && !linux

package locale


func GetLocale() string {
	return ""
}
