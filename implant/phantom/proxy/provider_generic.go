//go:build !(linux || darwin || windows)

package proxy


import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"log"
)

type providerDarwin struct {
	provider
}

func NewProvider(configFile string) Provider {
	c := new(providerDarwin)
	c.init(configFile)
	return c
}

func (p *providerDarwin) GetProxy(protocol string, targetUrlStr string) Proxy {
	targetUrl := ParseTargetURL(targetUrlStr, protocol)
	if proxy := p.provider.get(protocol, targetUrl); proxy != nil {
		return proxy
	}
	return p.readDarwinNetworkSettingProxy(protocol, targetUrl)
}

func (p *providerDarwin) GetHTTPProxy(targetUrl string) Proxy {
	return p.GetProxy(protocolHTTP, targetUrl)
}

func (p *providerDarwin) GetHTTPSProxy(targetUrl string) Proxy {
	return p.GetProxy(protocolHTTPS, targetUrl)
}

func (p *providerDarwin) GetFTPProxy(targetUrl string) Proxy {
	return p.GetProxy(protocolFTP, targetUrl)
}

func (p *providerDarwin) GetSOCKSProxy(targetUrl string) Proxy {
	return p.GetProxy(protocolSOCKS, targetUrl)
}

const (
	scUtilBinary          = "scutil"
	scUtilBinaryArgument  = "--proxy"
	scUtilProxyEnabled    = "Enable:1"
	scUtilProxyDisabled   = "Enable:0"
	scUtilPortPrefix      = "Port:"
	scUtilProxyPrefix     = "Proxy:"
	scUtilExceptionsList  = "ExceptionsList"
	exceptionsListPattern = "ExceptionsList.*:.*{(.|\n)*.}"
	srcScUtil             = "State:/Network/Global/Proxies"
)

func (p *providerDarwin) readDarwinNetworkSettingProxy(protocol string, targetUrl *url.URL) Proxy {
	proxy, err := p.parseScutildata(protocol, targetUrl, scUtilBinary, scUtilBinaryArgument)
	if err != nil {
		if isNotFound(err) {
			log.Printf("[proxy.Provider.readDarwinNetworkSettingProxy]: %s proxy is not enabled.\n", protocol)
		} else if isTimedOut(err) {
			log.Printf("[proxy.Provider.readDarwinNetworkSettingProxy]: Operation timed out. \n")
		} else {
			log.Printf("[proxy.Provider.readDarwinNetworkSettingProxy]: Failed to parse Scutil data, %s\n", err)
		}
	}
	return proxy
}

func (p *providerDarwin) parseScutildata(protocol string, targetUrl *url.URL, name string, arg ...string) (Proxy, error) {
	lookupProtocol := strings.ToUpper(protocol)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*1)
	defer cancel()

	cmd := p.proc(ctx, name, arg...)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return nil, new(timeoutError)
	}
	scutilData := out.String()
	scanner := bufio.NewScanner(strings.NewReader(scutilData))
	var enable bool
	var port string
	var host string
	var bypassProxyEnable bool
	regexEnable, err := regexp.Compile(lookupProtocol + scUtilProxyEnabled)
	if err != nil {
		return nil, err
	}
	regexDisable, err := regexp.Compile(lookupProtocol + scUtilProxyDisabled)
	if err != nil {
		return nil, err
	}
	regexPort, err := regexp.Compile(lookupProtocol + scUtilPortPrefix)
	if err != nil {
		return nil, err
	}
	regexProxy, err := regexp.Compile(lookupProtocol + scUtilProxyPrefix)
	if err != nil {
		return nil, err
	}
	regexBypassProxy, err := regexp.Compile(scUtilExceptionsList)
	if err != nil {
		return nil, err
	}

	for scanner.Scan() {
		str := strings.Replace(scanner.Text(), " ", "", -1)
		if !bypassProxyEnable {
			bypassProxyListFound := regexBypassProxy.FindStringIndex(str)
			if bypassProxyListFound != nil {
				bypassProxyEnable = true
			}
		}
		if !enable {
			protocolDisableFound := regexDisable.FindStringIndex(str)
			if protocolDisableFound != nil {
				break
			}
			protocolEnableFound := regexEnable.FindStringIndex(str)
			if protocolEnableFound != nil {
				enable = true
			}
		}
		if port == "" {
			portFoundLoc := regexPort.FindStringIndex(str)
			if portFoundLoc != nil {
				port = str[portFoundLoc[1]:]
			}
		}
		if host == "" {
			proxyFoundLoc := regexProxy.FindStringIndex(str)
			if proxyFoundLoc != nil {
				host = str[proxyFoundLoc[1]:]
			}
		}
	}
	if !enable {
		return nil, new(notFoundError)
	}

	proxyUrlStr := host + ":" + port
	proxyUrl, err := ParseURL(proxyUrlStr, "")
	if err != nil {
		return nil, err
	}
	src := srcScUtil
	proxy, err := NewProxy(proxyUrl, src)
	if err != nil {
		return nil, err
	}
	if bypassProxyEnable == false {
		return proxy, nil
	}
	proxyBypass, err := p.readScutilBypassProxy(scutilData)
	if err != nil {
		return nil, err
	}
	if proxyBypass != "" {
		bypass := p.isProxyBypass(targetUrl, proxyBypass, ",")
		log.Printf("[proxy.Provider.parseProxyInfo]: ProxyBypass=\"%s\", targetUrl=%s, bypass=%t", proxyBypass, targetUrl, bypass)
		if bypass {
			return nil, nil
		}
	}
	return proxy, nil
}

func (p *providerDarwin) readScutilBypassProxy(scutilData string) (string, error) {
	regexBypassProxy, err := regexp.Compile(exceptionsListPattern)
	if err != nil {
		return "", err
	}
	exceptionsListFound := regexBypassProxy.FindStringIndex(scutilData)
	if exceptionsListFound == nil {
		return "", nil
	}
	exceptionsList := scutilData[exceptionsListFound[0]:exceptionsListFound[1]]
	scanner := bufio.NewScanner(strings.NewReader(exceptionsList))
	firstLine := -1
	var bypassProxies string
	for scanner.Scan() {
		if firstLine == -1 {
			firstLine = 0
			continue
		}
		str := strings.Replace(scanner.Text(), " ", "", -1)
		s := fmt.Sprintf("%d:", firstLine)
		regexProxy, err := regexp.Compile(s)
		if err != nil {
			return "", err
		}
		firstLine += 1
		proxyFoundLoc := regexProxy.FindStringIndex(str)
		if proxyFoundLoc != nil {
			bypassProxyUrlStr := str[proxyFoundLoc[1]:]
			bypassProxies = bypassProxies + bypassProxyUrlStr + ","
		}
	}
	return bypassProxies, nil
}
