package wininet

import (
	"bytes"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
)

func convertFail(str string, err error) error {
	return fmt.Errorf(
		"failed to convert %s to Windows type: %w",
		str,
		err,
	)
}

func buildRequest(sessionHndl uintptr, r *Request) (uintptr, uintptr, error) {
	var connHndl uintptr
	var err error
	var flags uintptr
	var passwd string
	var port int64
	var query string
	var reqHndl uintptr
	var uri *url.URL

	if uri, err = url.Parse(r.URL); err != nil {
		return 0, 0, fmt.Errorf("failed to parse url %s: %w", r.URL, err)
	}

	passwd, _ = uri.User.Password()

	if uri.Port() != "" {
		if port, err = strconv.ParseInt(uri.Port(), 10, 64); err != nil {
			err = fmt.Errorf("port %s invalid: %w", uri.Port(), err)
			return 0, 0, err
		}
	}

	switch uri.Scheme {
	case "https":
		flags = InternetFlagSecure
	}

	connHndl, err = InternetConnectW(
		sessionHndl,
		uri.Hostname(),
		int(port),
		uri.User.Username(),
		passwd,
		InternetServiceHTTP,
		flags,
		0,
	)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to create connection: %w", err)
	}

	if uri.RawQuery != "" {
		query = "?" + uri.RawQuery
	}

	flags |= InternetFlagKeepConnection
	flags |= InternetFlagNoCookies

	reqHndl, err = HTTPOpenRequestW(
		connHndl,
		r.Method,
		uri.Path+query,
		"",
		"",
		[]string{},
		flags,
		0,
	)
	if err != nil {
		return connHndl, 0, fmt.Errorf("failed to open request: %w", err)
	}

	return connHndl, reqHndl, nil
}

var cookies []*Cookie

func buildResponse(reqHndl uintptr, req *Request) (*Response, error) {
	var b []byte
	var body io.ReadCloser
	var code int64
	var contentLen int64
	var err error
	var hdrs map[string][]string
	var major int
	var minor int
	var proto string
	var res *Response
	var status string

	b, err = queryResponse(reqHndl, HTTPQueryStatusCode, 0)
	if err != nil {
		return nil, err
	}

	status = string(b)
	if code, err = strconv.ParseInt(status, 10, 64); err != nil {
		return nil, fmt.Errorf("status %s invalid: %w", status, err)
	}

	b, err = queryResponse(reqHndl, HTTPQueryStatusText, 0)
	if err != nil {
		return nil, err
	} else if len(b) > 0 {
		status += " " + string(b)
	}

	cookies = getCookies(reqHndl)

	if proto, major, minor, hdrs, err = getHeaders(reqHndl); err != nil {
		return nil, err
	}

	if body, contentLen, err = readResponse(reqHndl); err != nil {
		return nil, err
	}

	res = &Response{
		Body:          body,
		ContentLength: contentLen,
		Header:        hdrs,
		Proto:         proto,
		ProtoMajor:    major,
		ProtoMinor:    minor,
		Status:        status,
		StatusCode:    int(code),
	}

	for _, c := range req.Cookies() {
		res.AddCookie(c)
	}

	for _, c := range cookies {
		res.AddCookie(c)
	}

	return res, nil
}

func getCookies(reqHndl uintptr) []*Cookie {
	var b []byte
	var cookies []*Cookie
	var err error
	var tmp []string

	for i := 0; ; i++ {
		b, err = queryResponse(
			reqHndl,
			HTTPQuerySetCookie,
			i,
		)
		if err != nil {
			break
		}

		tmp = strings.SplitN(string(b), "=", 2)
		cookies = append(
			cookies,
			&Cookie{Name: tmp[0], Value: tmp[1]},
		)
	}

	return cookies
}

func getHeaders(
	reqHndl uintptr,
) (string, int, int, map[string][]string, error) {
	var b []byte
	var err error
	var hdrs = map[string][]string{}
	var major int64
	var minor int64
	var proto string
	var tmp []string

	b, err = queryResponse(reqHndl, HTTPQueryRawHeadersCRLF, 0)
	if err != nil {
		return "", 0, 0, nil, err
	}

	for _, hdr := range strings.Split(string(b), "\r\n") {
		tmp = strings.SplitN(hdr, ": ", 2)

		if len(tmp) == 2 {
			if _, ok := hdrs[tmp[0]]; !ok {
				hdrs[tmp[0]] = []string{}
			}

			hdrs[tmp[0]] = append(hdrs[tmp[0]], tmp[1])
		} else if strings.HasPrefix(hdr, "HTTP") {
			proto = strings.Fields(hdr)[0]
			tmp = strings.Split(proto, ".")

			if len(tmp) >= 2 {
				tmp[0] = strings.Replace(tmp[0], "HTTP/", "", 1)

				major, err = strconv.ParseInt(tmp[0], 10, 64)
				if err != nil {
					err = fmt.Errorf("invalid HTTP version: %w", err)
					return "", 0, 0, nil, err
				}

				minor, err = strconv.ParseInt(tmp[1], 10, 64)
				if err != nil {
					err = fmt.Errorf("invalid HTTP version: %w", err)
					return "", 0, 0, nil, err
				}
			}
		}
	}

	return proto, int(major), int(minor), hdrs, nil
}

func queryResponse(reqHndl, info uintptr, idx int) ([]byte, error) {
	var buffer []byte
	var err error
	var size int

	if idx < 0 {
		idx = 0
	}

	err = HTTPQueryInfoW(reqHndl, info, &buffer, &size, &idx)
	if err != nil {
		buffer = make([]byte, size)

		err = HTTPQueryInfoW(
			reqHndl,
			info,
			&buffer,
			&size,
			&idx,
		)
		if err != nil {
			err = fmt.Errorf("failed to query info: %w", err)
			return []byte{}, err
		}
	}

	return buffer, nil
}

func readResponse(reqHndl uintptr) (io.ReadCloser, int64, error) {
	var b []byte
	var chunk []byte
	var chunkLen int64
	var contentLen int64
	var err error
	var n int64

	for {
		err = InternetQueryDataAvailable(reqHndl, &chunkLen)
		if err != nil {
			err = fmt.Errorf("failed to query data available: %w", err)
			break
		}

		if chunkLen == 0 {
			break
		}

		err = InternetReadFile(reqHndl, &chunk, chunkLen, &n)
		if err != nil {
			err = fmt.Errorf("failed to read data: %w", err)
			break
		}

		contentLen += chunkLen
		b = append(b, chunk...)
	}

	if err != nil {
		return nil, 0, err
	}

	return io.NopCloser(bytes.NewReader(b)), contentLen, nil
}

func sendRequest(reqHndl uintptr, r *Request) error {
	var err error
	var method uintptr

	method = HTTPAddreqFlagAdd
	method |= HTTPAddreqFlagCoalesceWithSemicolon


	for _, c := range r.Cookies() {
		err = HTTPAddRequestHeadersW(
			reqHndl,
			"Cookie: "+c.Name+"="+c.Value,
			method,
		)
		if err != nil {
			return fmt.Errorf("failed to add cookies: %w", err)
		}
	}

	method = HTTPAddreqFlagAdd
	method |= HTTPAddreqFlagReplace

	for k, v := range r.Headers {
		err = HTTPAddRequestHeadersW(
			reqHndl,
			k+": "+v,
			method,
		)
		if err != nil {
			return fmt.Errorf("failed to add request headers: %w", err)
		}
	}

	err = HTTPSendRequestW(
		reqHndl,
		"",
		0,
		r.Body,
		len(r.Body),
	)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}

	return nil
}
