package proxy

import (
	"github.com/stretchr/testify/assert"
	"net/url"
	"testing"
)

var dataProviderWindowsParseLpszProxy = []struct {
	lpszProxy string
	expect    string
}{
	{"1.2.3.4:8443", "1.2.3.4:8443"},
	{"1.2.3.4:8443;4.5.6.7:8999", "4.5.6.7:8999"},
	{"1.2.3.4:8443;http=4.5.6.7:8999", "1.2.3.4:8443"},
	{"http=1.2.3.4:8443;https=4.5.6.7:8999", "4.5.6.7:8999"},
	{"", ""},
	{"  ", "  "},
}

func TestProviderWindows_ParseLpszProxy(t *testing.T) {
	for _, tt := range dataProviderWindowsParseLpszProxy {
		t.Run(tt.lpszProxy, func(t *testing.T) {
			a := assert.New(t)
			p := newWindowsTestProvider()
			a.Equal(tt.expect, p.parseLpszProxy("https", tt.lpszProxy))
		})
	}
}

var dataProviderWindowsIsLpszProxyBypass = []struct {
	targetUrl   *url.URL
	proxyBypass string
	expect      bool
}{
	{nil, "someHost.com", false},
	{&url.URL{Host: "test:test"}, "someHost.com", false},
	{&url.URL{Host: "test:8080"}, "  ", false},
	{&url.URL{Host: "test:8080"}, ";", false},
	{&url.URL{Host: "test.endpoint.rapid7.com"}, "rapid7.com", true},
	{&url.URL{Host: "test.endpoint.rapid7.com:443"}, ".rapid7.com", true},
	{&url.URL{Host: "test.endpoint.rapid7.com:443"}, "*.rapid7.com", true},
	{&url.URL{Host: "test.endpoint.rapid7.com:443"}, "test.*.*.com", true},
	{&url.URL{Host: "test.endpoint.rapid7.com"}, "someHost;rapid7.com", true},
	{&url.URL{Host: "test.endpoint.rapid7.com"}, "*", true},
	{&url.URL{Host: "test.endpoint.rapid7.com"}, ";*", true},
	{&url.URL{Host: "test.endpoint.rapid7.com"}, "test.endpoint.rapid7.com", true},
	{&url.URL{Host: "localhost"}, "<local>", true},
	{&url.URL{Host: "localhost"}, "someHost;<local>", true},
	{&url.URL{Host: "[::1]"}, "<local>", true},
	{&url.URL{Host: "127.0.0.1"}, "<local>", true},
	{&url.URL{Host: "test.endpoint.rapid7.com"}, "someHost", false},
	{&url.URL{Host: "test.endpoint.rapid7.com"}, "<local>", false},
}

func TestProviderWindows_IsLpszProxyBypass(t *testing.T) {
	for _, tt := range dataProviderWindowsIsLpszProxyBypass {
		var tName string
		if tt.targetUrl == nil {
			tName = "nil"
		} else {
			tName = tt.targetUrl.String()
		}
		tName = tName + " " + tt.proxyBypass
		t.Run(tName, func(t *testing.T) {
			a := assert.New(t)
			p := newWindowsTestProvider()
			a.Equal(tt.expect, p.isLpszProxyBypass(tt.targetUrl, tt.proxyBypass))
		})
	}
}

func newWindowsTestProvider() *providerWindows {
	c := new(providerWindows)
	c.init("")
	return c
}
