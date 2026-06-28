package proxy

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
)

type Proxy interface {
	Protocol() string
	Host() string
	Port() uint16
	Username() (string, bool)
	Password() (string, bool)
	Src() string
	URL() *url.URL
	String() string
	MarshalJSON() ([]byte, error)
	toMap() map[string]interface{}
}

func NewProxy(u *url.URL, src string) (Proxy, error) {
	proxy := new(proxy)
	if err := proxy.init(u, src); err != nil {
		return nil, err
	}
	return proxy, nil
}

const (
	defaultPort = 8443
)

var defaultPorts = map[string]uint16{"": defaultPort, protocolHTTP: defaultPort, protocolHTTPS: defaultPort}

type proxy struct {
	protocol string
	host     string
	port     uint16
	user     *url.Userinfo
	src      string
}

func (p *proxy) init(u *url.URL, src string) error {
	if u == nil {
		return errors.New("nil URL")
	}
	scheme := strings.TrimSpace(strings.ToLower(u.Scheme))
	host, port, err := SplitHostPort(u)
	if err != nil {
		return err
	}
	if host == "" {
		return errors.New("empty host")
	}
	if port == 0 {
		port = defaultPorts[scheme]
	}
	if port == 0 {
		port = defaultPorts[""]
	}
	if port == 0 {
		return errors.New("port undefined")
	}
	p.protocol = scheme
	p.host = host
	p.port = port
	p.user = u.User
	p.src = src
	return nil
}

func (p *proxy) Protocol() string {
	return p.protocol
}

func (p *proxy) Host() string {
	return p.host
}

func (p *proxy) Port() uint16 {
	return p.port
}

func (p *proxy) Username() (string, bool) {
	if p.user == nil {
		return "", false
	}
	return p.user.Username(), true
}

func (p *proxy) Password() (string, bool) {
	if p.user == nil {
		return "", false
	}
	return p.user.Password()
}

func (p *proxy) Src() string {
	return p.src
}

func (p *proxy) URL() *url.URL {
	return &url.URL{
		Scheme: p.Protocol(),
		Host:   fmt.Sprintf("%s:%d", p.Host(), p.Port()),
		User:   p.user,
	}
}

func (p *proxy) String() string {
	var auth string
	if _, exists := p.Username(); exists {
		if _, exists := p.Password(); exists {
			auth = "<username>:<password>@"
		} else {
			auth = "<username>@"
		}
	}
	return fmt.Sprintf("%s://%s%s:%d", p.Protocol(), auth, p.Host(), p.Port())
}

func (p *proxy) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.toMap())
}

func (p *proxy) toMap() map[string]interface{} {
	m := map[string]interface{}{
		"protocol": p.Protocol(),
		"host":     p.Host(),
		"port":     p.Port(),
		"src":      p.Src(),
	}
	if usernameStr, exists := p.Username(); exists {
		m["username"] = usernameStr
	} else {
		m["username"] = nil
	}
	if passwordStr, exists := p.Password(); exists {
		m["password"] = passwordStr
	} else {
		m["password"] = nil
	}
	return m
}

type Dialer interface {
	Dial(network, addr string) (c net.Conn, err error)
}

type Auth struct {
	User, Password string
}

type direct struct{}

var Direct = direct{}

func (direct) Dial(network, addr string) (net.Conn, error) {
	return net.Dial(network, addr)
}

var proxySchemes map[string]func(*url.URL, Dialer) (Dialer, error)

func RegisterDialerType(scheme string, f func(*url.URL, Dialer) (Dialer, error)) {
	if proxySchemes == nil {
		proxySchemes = make(map[string]func(*url.URL, Dialer) (Dialer, error))
	}
	proxySchemes[scheme] = f
}

func FromURL(u *url.URL, forward Dialer) (Dialer, error) {
	var auth *Auth
	if u.User != nil {
		auth = new(Auth)
		auth.User = u.User.Username()
		if p, ok := u.User.Password(); ok {
			auth.Password = p
		}
	}

	if proxySchemes != nil {
		if f, ok := proxySchemes[u.Scheme]; ok {
			return f(u, forward)
		}
	}

	return nil, errors.New("proxy: unknown scheme: " + u.Scheme)
}
