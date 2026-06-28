//go:build !windows

package httpclient


import (
	"log"
)

func GetHTTPDriver(origin string, secure bool, opts *HTTPOptions) (HTTPDriver, error) {
	switch opts.Driver {

	case goHTTPDriver:
		return GoHTTPDriver(origin, secure, opts)

	default:
		log.Printf("WARNING: unknown HTTP driver: %s", opts.Driver)
		return GoHTTPDriver(origin, secure, opts)
	}
}
