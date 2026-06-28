package proxy

type providerLinux struct {
	provider
}

func NewProvider(configFile string) Provider {
	c := new(providerLinux)
	c.init(configFile)
	return c
}

func (p *providerLinux) GetProxy(protocol string, targetUrlStr string) Proxy {
	return p.provider.get(protocol, ParseTargetURL(targetUrlStr, protocol))
}

func (p *providerLinux) GetHTTPProxy(targetUrl string) Proxy {
	return p.GetProxy(protocolHTTP, targetUrl)
}

func (p *providerLinux) GetHTTPSProxy(targetUrl string) Proxy {
	return p.GetProxy(protocolHTTPS, targetUrl)
}

func (p *providerLinux) GetFTPProxy(targetUrl string) Proxy {
	return p.GetProxy(protocolFTP, targetUrl)
}

func (p *providerLinux) GetSOCKSProxy(targetUrl string) Proxy {
	return p.GetProxy(protocolSOCKS, targetUrl)
}
