package httpclient


import (

	"log"

	"github.com/cryptdefender3232/phantom/implant/phantom/transports/httpclient/drivers/win/wininet"
)

var (
	wininetDriver = "wininet"
)

func GetHTTPDriver(origin string, secure bool, opts *HTTPOptions) (HTTPDriver, error) {
	switch opts.Driver {

	case goHTTPDriver:
		log.Printf("Using go http driver")
		return GoHTTPDriver(origin, secure, opts)

	case wininetDriver:
		log.Printf("Using wininet driver")
		return WininetDriver(origin, secure, opts)

	default:
		log.Printf("WARNING: unknown HTTP driver: %s", opts.Driver)
		return GoHTTPDriver(origin, secure, opts)
	}
}

func WininetDriver(origin string, secure bool, opts *HTTPOptions) (HTTPDriver, error) {
	wininetClient, err := wininet.NewClient(userAgent)
	if err != nil {
		return nil, err
	}
	wininetClient.TLSClientConfig.InsecureSkipVerify = true
	wininetClient.AskProxyCreds = opts.AskProxyCreds
	return wininetClient, nil
}
