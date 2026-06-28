package wininet

import (
	"io"
)

type Response struct {
	Body          io.ReadCloser
	cookies       []*Cookie
	ContentLength int64
	Header        map[string][]string
	Proto         string
	ProtoMajor    int
	ProtoMinor    int
	Status        string
	StatusCode    int
}

func (r *Response) AddCookie(cookie *Cookie) {
	for i, c := range r.cookies {
		if cookie.Name == c.Name {
			r.cookies = append(r.cookies[:i], r.cookies[i+1:]...)
			break
		}
	}

	r.cookies = append(r.cookies, cookie)
}

func (r *Response) Cookie(name string) (*Cookie, error) {
	for _, c := range r.cookies {
		if name == c.Name {
			return c, nil
		}
	}

	return nil, ErrNoCookie
}

func (r *Response) Cookies() []*Cookie {
	return r.cookies
}
