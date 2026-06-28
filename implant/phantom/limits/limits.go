package limits


import (
	"log"
	"os"

	"runtime"

	"os/user"

	"regexp"

	"time"

	"strings"

	"github.com/cryptdefender3232/phantom/implant/phantom/locale"
)

func ExecLimits() {

	PlatformLimits()

	ok, err := isDomainJoined()
	if err == nil && !ok {
		os.Exit(1)
	}

	hostname, err := os.Hostname()
	if err == nil && strings.ToLower(hostname) != strings.ToLower("{{.Config.LimitHostname}}") {
		log.Printf("%#v != %#v", strings.ToLower(hostname), strings.ToLower("{{.Config.LimitHostname}}"))
		os.Exit(1)
	}

	currentUser, _ := user.Current()
	if runtime.GOOS == "windows" {
		username := strings.Split(currentUser.Username, "\\")
		if len(username) == 2 && username[1] != "{{.Config.LimitUsername}}" {
			log.Printf("%#v != %#v", currentUser.Name, "{{.Config.LimitUsername}}")
			os.Exit(1)
		}
	} else if currentUser.Name != "{{.Config.LimitUsername}}" {
		log.Printf("%#v != %#v", currentUser.Name, "{{.Config.LimitUsername}}")
		os.Exit(1)
	}

	expiresAt, err := time.Parse(time.RFC3339, "{{.Config.LimitDatetime}}")
	if err == nil && time.Now().After(expiresAt) {
		log.Printf("Timelimit %#v expired", "{{.Config.LimitDatetime}}")
		os.Exit(1)
	}

	if _, err := os.Stat(`{{.Config.LimitFileExists}}`); err != nil {
		log.Printf("Error statting %s: %s", `{{.Config.LimitFileExists}}`, err)
		os.Exit(1)
	}

	locale := locale.GetLocale()
	match, err := regexp.MatchString(`{{.Config.LimitLocale}}`, locale)
	if !match {
		if err != nil {
			log.Printf("LimitLocale regexp: %s", err)
		} else {
			log.Printf("LimitLocale regexp %#v does not match %#v", `{{.Config.LimitLocale}}`, locale)
		}
		_ = err
		os.Exit(1)
	}

	log.Printf("Limit checks completed")

	os.Executable()
}
