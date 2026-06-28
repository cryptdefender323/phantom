package util


import (
	"errors"
	"regexp"
)

func AllowedName(name string) error {
	if name != "" {
		isAllowed := regexp.MustCompile(`^[[:alnum:]\.\-_]+$`).MatchString
		additionalDeny := regexp.MustCompile(`^\.\.|^\.$`).MatchString
		if !isAllowed(name) {
			return errors.New("name must be alphanumeric or .-_ only")
		} else if additionalDeny(name) {
			return errors.New("name cannot be \".\", \"..\", or start with \"..\"")
		} else {
			return nil
		}
	} else {
		return errors.New("name cannot be blank")
	}
}
