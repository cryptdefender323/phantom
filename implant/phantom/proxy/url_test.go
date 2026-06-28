package proxy

import (
	"errors"
	"github.com/stretchr/testify/assert"
	"net/url"
	"testing"
)

var dataParseURL = []struct {
	rawUrl        string
	defaultScheme string
	expectUrl     *url.URL
	expectError   error
}{
	{"https://test", "", &url.URL{Scheme: "https", Host: "test"}, nil},
	{"https://test:8080", "", &url.URL{Scheme: "https", Host: "test:8080"}, nil},
	{"https://1.2.3.4:8080", "", &url.URL{Scheme: "https", Host: "1.2.3.4:8080"}, nil},
	{"https://1.2.3.4:8080?test123= v1&test456", "", &url.URL{Scheme: "https", Host: "1.2.3.4:8080", RawQuery: "test123= v1&test456"}, nil},
	{"https://1.2.3.4:8080?test123= v1&test456#fragment1", "", &url.URL{Scheme: "https", Host: "1.2.3.4:8080", RawQuery: "test123= v1&test456", Fragment: "fragment1"}, nil},
	{"https://1.2.3.4:8080#fragment1", "", &url.URL{Scheme: "https", Host: "1.2.3.4:8080", Fragment: "fragment1"}, nil},
	{"https://username:password@1.2.3.4:8080", "", &url.URL{Scheme: "https", Host: "1.2.3.4:8080", User: url.UserPassword("username", "password")}, nil},
	{"//test123:8080", "", &url.URL{Scheme: "", Host: "test123:8080"}, nil},
	{"//test123", "", &url.URL{Scheme: "", Host: "test123"}, nil},
	{"1.2.3.4:8080", "", &url.URL{Host: "1.2.3.4:8080"}, nil},
	{"1.2.3.4:8080", "https", &url.URL{Scheme: "https", Host: "1.2.3.4:8080"}, nil},
	{"1.2.3.4:8080?test123= v1&test456", "", &url.URL{Host: "1.2.3.4:8080", RawQuery: "test123= v1&test456"}, nil},
	{"1.2.3.4:8080?test123= v1&test456#fragment1", "", &url.URL{Host: "1.2.3.4:8080", RawQuery: "test123= v1&test456", Fragment: "fragment1"}, nil},
	{"  https://test  ", "", &url.URL{Scheme: "https", Host: "test"}, nil},
	{"", "", &url.URL{}, nil},
	{"", "https", &url.URL{Scheme: "https"}, nil},
	{"://test:8080", "", nil, errors.New("parse ://test:8080: missing protocol scheme")},
}

func TestParseURL(t *testing.T) {
	for _, tt := range dataParseURL {
		t.Run(tt.rawUrl, func(t *testing.T) {
			a := assert.New(t)
			parsedUrl, err := ParseURL(tt.rawUrl, tt.defaultScheme)
			if tt.expectUrl == nil {
				a.Nil(parsedUrl)
			} else {
				a.Equal(tt.expectUrl, parsedUrl)
			}
			if tt.expectError == nil {
				a.Nil(err)
			} else {
				assertErrEqualIgnoreQuotes(t, tt.expectError, err)
			}
		})
	}
}

var dataParseTargetURL = []struct {
	rawUrl    string
	expectUrl *url.URL
}{
	{"https://test", &url.URL{Scheme: "https", Host: "test"}},
	{"https://test:8080", &url.URL{Scheme: "https", Host: "test:8080"}},
	{"https://1.2.3.4:8080", &url.URL{Scheme: "https", Host: "1.2.3.4:8080"}},
	{"https://1.2.3.4?test123=v1&test456", &url.URL{Scheme: "https", Host: "1.2.3.4"}},
	{"https://1.2.3.4?test123=v1&test456#fragment1", &url.URL{Scheme: "https", Host: "1.2.3.4"}},
	{"https://1.2.3.4#fragment1", &url.URL{Scheme: "https", Host: "1.2.3.4"}},
	{"https://username:password@1.2.3.4:8080", &url.URL{Scheme: "https", Host: "1.2.3.4:8080"}},
	{"  https://test  ", &url.URL{Scheme: "https", Host: "test"}},
	{"test", &url.URL{Scheme: "", Host: "test"}},
	{"test:8080", &url.URL{Scheme: "", Host: "test:8080"}},
	{"test:8080?Test123=v1", &url.URL{Scheme: "", Host: "test:8080"}},
	{"test:8080?Test123=v1#fragment1", &url.URL{Scheme: "", Host: "test:8080"}},
	{"", &url.URL{Scheme: "", Host: "*"}},
	{"*", &url.URL{Scheme: "", Host: "*"}},
	{"  *  ", &url.URL{Scheme: "", Host: "*"}},
	{"://test:8080", &url.URL{Scheme: "", Host: "*"}},
}

func TestParseTargetURL(t *testing.T) {
	for _, tt := range dataParseTargetURL {
		t.Run(tt.rawUrl, func(t *testing.T) {
			a := assert.New(t)
			a.Equal(tt.expectUrl, ParseTargetURL(tt.rawUrl, ""))
		})
	}
}

var dataPrefixScheme = []struct {
	rawUrl        string
	defaultScheme string
	expectUrlStr  string
}{
	{"test123", "", "//test123"},
	{"test123", "https", "https://test123"},
	{"https://test123", "", "https://test123"},
	{"https://test123", "someScheme", "https://test123"},
	{"//", "", "//"},
	{"//test123", "", "//test123"},
	{"//test123", "https", "https://test123"},
	{"", "", "//"},
	{"  ", "", "//  "},
}

func TestPrefixScheme(t *testing.T) {
	for _, tt := range dataPrefixScheme {
		t.Run(tt.rawUrl, func(t *testing.T) {
			a := assert.New(t)
			a.Equal(tt.expectUrlStr, prefixScheme(tt.rawUrl, tt.defaultScheme))
		})
	}
}

var dataSplitHostPort = []struct {
	u          *url.URL
	expectHost string
	expectPort uint16
	expectErr  error
}{
	{&url.URL{Host: "test:8080"}, "test", 8080, nil},
	{&url.URL{Host: "test"}, "test", 0, nil},
	{&url.URL{Host: "1.2.3.4:8080"}, "1.2.3.4", 8080, nil},
	{&url.URL{Host: "1.2.3.4"}, "1.2.3.4", 0, nil},
	{&url.URL{Host: "[2001:0db8:85a3:0000:0000:8a2e:0370:7333]"}, "[2001:0db8:85a3:0000:0000:8a2e:0370:7333]", 0, nil},
	{&url.URL{Host: "[2001:0db8:85a3:0000:0000:8a2e:0370:7333]:8080"}, "[2001:0db8:85a3:0000:0000:8a2e:0370:7333]", 8080, nil},
	{&url.URL{Host: "test:0"}, "test", 0, nil},
	{&url.URL{Host: "test:65535"}, "test", 65535, nil},
	{&url.URL{Host: "test1:test2"}, "", 0, errors.New("SplitHostPort test1:test2: strconv.ParseUint: parsing \"test2\": invalid syntax")},
	{&url.URL{Host: "test1:65536"}, "", 0, errors.New("SplitHostPort test1:65536: strconv.ParseUint: parsing \"65536\": value out of range")},
	{&url.URL{Host: "test1:-1"}, "", 0, errors.New("SplitHostPort test1:-1: strconv.ParseUint: parsing \"-1\": invalid syntax")},
	{nil, "", 0, errors.New("SplitHostPort nil: nil URL")},
}

func TestSplitHostPort(t *testing.T) {
	for _, tt := range dataSplitHostPort {
		var tName string
		if tt.u == nil {
			tName = "nil"
		} else {
			tName = tt.u.Host
		}
		t.Run(tName, func(t *testing.T) {
			a := assert.New(t)
			host, port, err := SplitHostPort(tt.u)
			a.Equal(tt.expectHost, host)
			a.Equal(tt.expectPort, port)
			if tt.expectErr == nil {
				a.Nil(err)
			} else {
				assertErrEqualIgnoreQuotes(t, tt.expectErr, err)
			}
		})
	}
}

var dataIsLoopbackHost = []struct {
	host   string
	expect bool
}{
	{"localhost", true},
	{"  localhost  ", true},
	{"127.0.0.1", true},
	{"::1", true},
	{"[::1]", true},
	{"", false},
	{"1.2.3.4", false},
	{"test.endpoint.rapid7.com", false},
	{"test.endpoint.rapid7.com", false},
}

func TestIsLoopbackHost(t *testing.T) {
	for _, tt := range dataIsLoopbackHost {
		t.Run(tt.host, func(t *testing.T) {
			a := assert.New(t)
			a.Equal(tt.expect, IsLoopbackHost(tt.host))
		})
	}
}
