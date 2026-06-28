package proxy

import (
	"log"
	"reflect"


	"net/url"
	"strings"

	"github.com/cryptdefender3232/phantom/implant/phantom/winhttp"
)

func NewProvider(configFile string) Provider {
	c := new(providerWindows)
	c.init(configFile)
	return c
}

func (p *providerWindows) GetProxy(protocol string, targetUrlStr string) Proxy {
	targetUrl := ParseTargetURL(targetUrlStr, protocol)
	proxy := p.provider.get(protocol, targetUrl)
	if proxy != nil {
		return proxy
	}
	return p.readWinHttpProxy(protocol, targetUrl)
}

func (p *providerWindows) GetHTTPProxy(targetUrl string) Proxy {
	return p.GetProxy(protocolHTTP, targetUrl)
}

func (p *providerWindows) GetHTTPSProxy(targetUrl string) Proxy {
	return p.GetProxy(protocolHTTPS, targetUrl)
}

func (p *providerWindows) GetFTPProxy(targetUrl string) Proxy {
	return p.GetProxy(protocolFTP, targetUrl)
}

func (p *providerWindows) GetSOCKSProxy(targetUrl string) Proxy {
	return p.GetProxy(protocolSOCKS, targetUrl)
}

const (
	userAgent        = "ir_agent"
	srcAutoDetect    = "WinHTTP:AutoDetect"
	srcAutoConfigUrl = "WinHTTP:AutoConfigUrl"
	srcNamedProxy    = "WinHTTP:NamedProxy"
	srcWinHttp       = "WinHTTP:WinHttpDefault"
)

type providerWindows struct {
	provider
}

func (p *providerWindows) readWinHttpProxy(protocol string, targetUrl *url.URL) Proxy {
	ieProxyConfig, err := p.getIeProxyConfigCurrentUser()
	if err != nil {
		log.Printf("[proxy.Provider.readWinHttpProxy] Failed to read IE proxy config: %s\n", err)
	} else {
		defer p.freeWinHttpResource(ieProxyConfig)
		if ieProxyConfig.FAutoDetect {
			proxy, err := p.getProxyAutoDetect(protocol, targetUrl)
			if err == nil {
				return proxy
			} else if !isNotFound(err) {
				log.Printf("[proxy.Provider.readWinHttpProxy] No proxy discovered via AutoDetect: %s\n", err)
			}
		}
		if autoConfigUrl := winhttp.LpwstrToString(ieProxyConfig.LpszAutoConfigUrl); autoConfigUrl != "" {
			proxy, err := p.getProxyAutoConfigUrl(protocol, targetUrl, autoConfigUrl)
			if err == nil {
				return proxy
			} else if !isNotFound(err) {
				log.Printf("[proxy.Provider.readWinHttpProxy] No proxy discovered via AutoConfigUrl, %s: %s\n", autoConfigUrl, err)
			}
		}
		proxy, err := p.parseProxyInfo(srcNamedProxy, protocol, targetUrl, ieProxyConfig.LpszProxy, ieProxyConfig.LpszProxyBypass)
		if err == nil {
			return proxy
		} else if !isNotFound(err) {
			log.Printf("[proxy.Provider.readWinHttpProxy] Failed to parse named proxy: %s\n", err)
		}
	}
	proxy, err := p.getProxyWinHttpDefault(protocol, targetUrl)
	if err == nil {
		return proxy
	} else if !isNotFound(err) {
		log.Printf("[proxy.Provider.readWinHttpProxy] Failed to parse WinHttp default proxy info: %s\n", err)
	}
	return nil
}

func (p *providerWindows) getIeProxyConfigCurrentUser() (*winhttp.CurrentUserIEProxyConfig, error) {
	ieProxyConfig, err := winhttp.GetIEProxyConfigForCurrentUser()
	if err != nil {
		return nil, err
	}
	return ieProxyConfig, nil
}

func (p *providerWindows) getProxyAutoDetect(protocol string, targetUrl *url.URL) (Proxy, error) {
	return p.getProxyForUrl(srcAutoDetect, protocol, targetUrl,
		&winhttp.AutoProxyOptions{
			DwFlags:                winhttp.WINHTTP_AUTOPROXY_AUTO_DETECT,
			DwAutoDetectFlags:      winhttp.WINHTTP_AUTO_DETECT_TYPE_DHCP | winhttp.WINHTTP_AUTO_DETECT_TYPE_DNS_A,
			FAutoLogonIfChallenged: true,
		})
}

func (p *providerWindows) getProxyAutoConfigUrl(protocol string, targetUrl *url.URL, autoConfigUrl string) (Proxy, error) {
	return p.getProxyForUrl(srcAutoConfigUrl, protocol, targetUrl,
		&winhttp.AutoProxyOptions{
			DwFlags:                winhttp.WINHTTP_AUTOPROXY_CONFIG_URL,
			LpszAutoConfigUrl:      winhttp.StringToLpwstr(autoConfigUrl),
			FAutoLogonIfChallenged: true,
		})
}

func (p *providerWindows) getProxyWinHttpDefault(protocol string, targetUrl *url.URL) (Proxy, error) {
	pInfo, err := winhttp.GetDefaultProxyConfiguration()
	if err != nil {
		return nil, err
	}
	defer p.freeWinHttpResource(pInfo)
	return p.parseProxyInfo(srcWinHttp, protocol, targetUrl, pInfo.LpszProxy, pInfo.LpszProxyBypass)
}

func (p *providerWindows) getProxyForUrl(src string, protocol string, targetUrl *url.URL, autoProxyOptions *winhttp.AutoProxyOptions) (Proxy, error) {
	pInfo, err := p.getProxyInfoForUrl(targetUrl, autoProxyOptions)
	if err != nil {
		return nil, err
	}
	defer p.freeWinHttpResource(pInfo)
	return p.parseProxyInfo(src, protocol, targetUrl, pInfo.LpszProxy, pInfo.LpszProxyBypass)
}

func (p *providerWindows) getProxyInfoForUrl(targetUrl *url.URL, autoProxyOptions *winhttp.AutoProxyOptions) (*winhttp.ProxyInfo, error) {
	h, err := winhttp.Open(
		winhttp.StringToLpwstr(userAgent),
		winhttp.WINHTTP_ACCESS_TYPE_NO_PROXY,
		winhttp.StringToLpwstr(""),
		winhttp.StringToLpwstr(""),
		0)
	if err != nil {
		return nil, err
	}
	defer p.closeHandle(h)
	err = winhttp.SetTimeouts(h, p.resolveTimeout, p.connectTimeout, p.sendTimeout, p.receiveTimeout)
	if err != nil {
		return nil, err
	}
	proxyInfo, err := winhttp.GetProxyForUrl(h, winhttp.StringToLpwstr(targetUrl.String()), autoProxyOptions)
	if err != nil {
		return nil, err
	}
	return proxyInfo, nil
}

func (p *providerWindows) parseProxyInfo(src string, protocol string, targetUrl *url.URL, lpszProxy winhttp.Lpwstr, lpszProxyBypass winhttp.Lpwstr) (Proxy, error) {
	proxyUrlStr := p.parseLpszProxy(protocol, winhttp.LpwstrToString(lpszProxy))
	if proxyUrlStr == "" {
		return nil, new(notFoundError)
	}
	proxyUrl, err := ParseURL(proxyUrlStr, "")
	if err != nil {
		return nil, err
	}
	proxyBypass := winhttp.LpwstrToString(lpszProxyBypass)
	if proxyBypass != "" {
		bypass := p.isLpszProxyBypass(targetUrl, proxyBypass)
		log.Printf("[proxy.Provider.parseProxyInfo]: lpszProxyBypass=\"%s\", targetUrl=%s, bypass=%t", proxyBypass, targetUrl, bypass)
		if bypass {
			return nil, new(notFoundError)
		}
	}
	return NewProxy(proxyUrl, src)
}

func (p *providerWindows) parseLpszProxy(protocol string, lpszProxy string) string {
	m := ""
	for _, s := range strings.Split(lpszProxy, ";") {
		parts := strings.SplitN(s, "=", 2)
		if len(parts) < 2 {
			m = s
		} else if strings.TrimSpace(parts[0]) == protocol {
			m = parts[1]
			break
		}
	}
	return m
}

func (p *providerWindows) isLpszProxyBypass(targetUrl *url.URL, lpszProxyBypass string) bool {
	return p.isProxyBypass(targetUrl, lpszProxyBypass, ";")
}

func (p *providerWindows) closeHandle(h winhttp.HInternet) {
	if err := winhttp.CloseHandle(h); err != nil {
		log.Printf("[proxy.Provider.closeHandle] Failed to close handle \"%d\": %s\n", h, err)
	}
}

func (p *providerWindows) freeWinHttpResource(r winhttp.Allocated) {
	if r == nil {
		return
	}
	if err := r.Free(); err != nil {
		log.Printf("[proxy.Provider.readWinHttp] Failed to free struct \"%s\": %s\n", reflect.TypeOf(r), err)
	}
}
