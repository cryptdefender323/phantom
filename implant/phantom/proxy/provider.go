package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"log"

	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Provider interface {
	GetProxy(protocol string, targetUrl string) Proxy

	GetHTTPProxy(targetUrl string) Proxy

	GetHTTPSProxy(targetUrl string) Proxy

	GetFTPProxy(targetUrl string) Proxy

	GetSOCKSProxy(targetUrl string) Proxy
	SetTimeouts(resolve int, connect int, send int, receive int)
}

const (
	protocolHTTP          = "http"
	protocolHTTPS         = "https"
	protocolFTP           = "ftp"
	protocolSOCKS         = "socks"
	proxyKeyFormat        = "%s_PROXY"
	noProxyKeyUpper       = "NO_PROXY"
	noProxyKeyLower       = "no_proxy"
	prefixSOCKS           = protocolSOCKS
	prefixAll             = "all"
	targetUrlWildcard     = "*"
	domainDelimiter       = "."
	bypassLocal           = "<local>"
	srcConfigurationFile  = "ConfigurationFile"
	srcEnvironmentFmt     = "Environment[%s]"
	defaultResolveTimeout = 5000
	defaultConnectTimeout = 5000
	defaultSendTimeout    = 20000
	defaultReceiveTimeout = 20000
)

type getEnvAdapter func(string) string

type commandAdapter func(context.Context, string, ...string) *exec.Cmd

type provider struct {
	configFile     string
	getEnv         getEnvAdapter
	proc           commandAdapter
	resolveTimeout int
	connectTimeout int
	sendTimeout    int
	receiveTimeout int
}

func (p *provider) init(configFile string) {
	p.configFile = configFile
	p.getEnv = os.Getenv
	p.proc = exec.CommandContext
	p.resolveTimeout = defaultResolveTimeout
	p.connectTimeout = defaultConnectTimeout
	p.sendTimeout = defaultSendTimeout
	p.receiveTimeout = defaultReceiveTimeout
}

func (p *provider) SetTimeouts(resolve int, connect int, send int, receive int) {
	p.resolveTimeout = resolve
	p.connectTimeout = connect
	p.sendTimeout = send
	p.receiveTimeout = receive
}

func (p *provider) get(protocol string, targetUrl *url.URL) Proxy {
	proxy := p.readConfigFileProxy(protocol)
	if proxy != nil {
		return proxy
	}
	return p.readSystemEnvProxy(protocol, targetUrl)
}

func (p *provider) readConfigFileProxy(protocol string) Proxy {
	proxyJson, err := p.unmarshalProxyConfigFile()
	if err != nil {
		log.Printf("[proxy.Provider.readConfigFileProxy]: %s\n", err)
		return nil
	}
	uStr, exists := proxyJson[protocol]
	if !exists {
		return nil
	}
	uUrl, uErr := ParseURL(uStr, "")
	var uProxy Proxy
	if uErr == nil {
		uProxy, uErr = NewProxy(uUrl, srcConfigurationFile)
	}
	if uErr != nil {
		log.Printf("[proxy.Provider.readConfigFileProxy]: invalid config file proxy, skipping \"%s\": \"%s\"\n", protocol, uStr)
		return nil
	}
	return uProxy
}

func (p *provider) unmarshalProxyConfigFile() (map[string]string, error) {
	m := map[string]string{}
	if p.configFile == "" {
		return m, nil
	}
	f := filepath.Join(p.configFile)
	stat, err := os.Stat(f)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
		return nil, errors.New(fmt.Sprintf("proxy configuration file not present: %s", f))
	} else if stat.IsDir() {
		return nil, errors.New(fmt.Sprintf("proxy configuration file is a directory: %s", f))
	} else if stat.Size() <= 0 {
		return nil, errors.New(fmt.Sprintf("proxy configuration file empty: %s", f))
	} else if stat.Size() > 1048576 {
		return nil, errors.New(fmt.Sprintf("proxy configuration file too large: %s", f))
	}
	out, err := os.ReadFile(f)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("failed to read proxy configuration file: %s: %s", f, err))
	}

	if err = json.Unmarshal(out, &m); err != nil {
		return nil, errors.New(fmt.Sprintf("failed to unmarshal proxy configuration file: %s: %s", f, err))
	}
	for protocol, v := range m {
		delete(m, protocol)
		m[strings.ToLower(protocol)] = v
	}
	return m, nil
}

func (p *provider) readSystemEnvProxy(prefix string, targetUrl *url.URL) Proxy {
	if strings.HasPrefix(prefix, prefixSOCKS) {
		prefix = prefixAll
	}
	keys := []string{
		strings.ToUpper(fmt.Sprintf(proxyKeyFormat, prefix)),
		strings.ToLower(fmt.Sprintf(proxyKeyFormat, prefix))}
	noProxyValues := map[string]string{
		noProxyKeyUpper: p.getEnv(noProxyKeyUpper),
		noProxyKeyLower: p.getEnv(noProxyKeyLower)}
K:
	for _, key := range keys {
		proxy, err := p.parseEnvProxy(key)
		if err != nil {
			if !isNotFound(err) {
				log.Printf("[proxy.Provider.readSystemEnvProxy]: failed to parse \"%s\" value: %s\n", key, err)
			}
			continue
		}
		bypass := false
		for noProxyKey, proxyBypass := range noProxyValues {
			if proxyBypass == "" {
				continue
			}
			bypass = p.isProxyBypass(targetUrl, proxyBypass, ",")
			log.Printf("[proxy.Provider.readSystemEnvProxy]: \"%s\"=\"%s\", targetUrl=%s, bypass=%t", noProxyKey, proxyBypass, targetUrl, bypass)
			noProxyKey = noProxyKey
			if bypass {
				continue K
			}
		}
		return proxy
	}
	return nil
}

func (p *provider) isProxyBypass(targetUrl *url.URL, proxyBypass string, sep string) bool {
	targetHost, _, _ := SplitHostPort(targetUrl)
	for _, s := range strings.Split(proxyBypass, sep) {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		} else if s == bypassLocal {
			if IsLoopbackHost(targetHost) {
				return true
			}
		}
		if m, err := filepath.Match(s, targetHost); err != nil {
			return false
		} else if m {
			return true
		}
		if strings.Index(s, targetUrlWildcard) != 0 {
			if strings.Index(s, domainDelimiter) != 0 {
				s = domainDelimiter + s
			}
			s = targetUrlWildcard + s
		}
		if m, err := filepath.Match(s, targetHost); err != nil {
			return false
		} else if m {
			return true
		}
	}
	return false
}

func (p *provider) parseEnvProxy(key string) (Proxy, error) {
	proxyUrl, err := p.parseEnvURL(key)
	if err != nil {
		return nil, err
	}
	proxy, err := NewProxy(proxyUrl, fmt.Sprintf(srcEnvironmentFmt, key))
	if err != nil {
		return nil, err
	}
	return proxy, nil
}

func (p *provider) parseEnvURL(key string) (*url.URL, error) {
	value := strings.TrimSpace(p.getEnv(key))
	if value != "" {
		return ParseURL(value, "")
	}
	return nil, new(notFoundError)
}

type notFoundError struct{}

func (e notFoundError) Error() string {
	return "No proxy found"
}

type timeoutError struct{}

func (e timeoutError) Error() string {
	return "Timed out"
}

func isNotFound(e error) bool {
	switch e.(type) {
	case *notFoundError:
		return true
	case notFoundError:
		return true
	default:
		return false
	}
}

func isTimedOut(e error) bool {
	switch e.(type) {
	case *timeoutError:
		return true
	case timeoutError:
		return true
	default:
		return false
	}
}
