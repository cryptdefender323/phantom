package dnsclient


import (
	"context"
	"net"
	"strings"
	"time"

	"log"

	"github.com/cryptdefender3232/phantom/implant/phantom/encoders"
)

func NewSystemResolver() DNSResolver {
	return &SystemResolver{
		base64: encoders.Base64Encoder{},
	}
}

type SystemResolver struct {
	base64 encoders.Base64Encoder
}

func (r *SystemResolver) Address() string {
	return "system"
}

func (r *SystemResolver) A(domain string) ([]byte, time.Duration, error) {
	log.Printf("[dns] %s->A record of %s?", r.Address(), domain)
	started := time.Now()
	ips, err := net.LookupIP(domain)
	rtt := time.Since(started)
	if err != nil {
		return nil, rtt, err
	}
	var addrs []byte
	for _, ip := range ips {
		if ip.To4() != nil {
			addrs = append(addrs, ip.To4()...)
		}
		if ip.To16() != nil {
			addrs = append(addrs, ip.To16()...)
		}
	}
	return addrs, rtt, nil
}

func (r *SystemResolver) AAAA(domain string) ([]byte, time.Duration, error) {
	log.Printf("[dns] %s->AAAA record of %s?", r.Address(), domain)
	started := time.Now()
	ips, err := net.DefaultResolver.LookupIP(context.Background(), "ip4", domain)
	rtt := time.Since(started)
	if err != nil {
		return nil, rtt, err
	}
	var addrs []byte
	for _, ip := range ips {
		if ip.To16() != nil {
			addrs = append(addrs, ip.To16()...)
		}
	}
	return addrs, rtt, nil
}

func (r *SystemResolver) TXT(domain string) ([]byte, time.Duration, error) {
	log.Printf("[dns] %s->A record of %s?", r.Address(), domain)
	started := time.Now()
	txts, err := net.LookupTXT(domain)
	rtt := time.Since(started)
	if err != nil {
		return nil, rtt, err
	}
	data, err := r.base64.Decode([]byte(strings.Join(txts, "")))
	return data, rtt, err
}
