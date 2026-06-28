package wininet

import "errors"

var ErrNoCookie = errors.New("named cookie not present")

const (
	MethodConnect string = "CONNECT"
	MethodDelete  string = "DELETE"
	MethodGet     string = "GET"
	MethodHead    string = "HEAD"
	MethodOptions string = "OPTIONS"
	MethodPatch   string = "PATCH"
	MethodPost    string = "POST"
	MethodPut     string = "PUT"
	MethodTrace   string = "TRACE"
)
