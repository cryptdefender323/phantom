//go:build darwin || linux || windows

package locale



import (
	"github.com/cryptdefender3232/phantom/implant/phantom/locale/jibberjabber"
)

func GetLocale() string {
	userLocale, err := jibberjabber.DetectIETF()
	if err != nil {
		return ""
	}
	return userLocale
}
