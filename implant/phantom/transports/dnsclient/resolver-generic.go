package dnsclient


import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"net"
	"strings"
	"time"

	"log"

	"github.com/cryptdefender3232/phantom/implant/phantom/encoders"
	"github.com/miekg/dns"
)

var (
	ErrInvalidRcode = errors.New("invalid rcode")
)

func NewGenericResolver(address string, port string, retryWait time.Duration, retries int, timeout time.Duration, parent string) DNSResolver {
	if retries < 1 {
		retries = 1
	}
	return &GenericResolver{
		address:   net.JoinHostPort(address, port),
		retries:   retries,
		retryWait: retryWait,
		resolver: &dns.Client{
			ReadTimeout:  timeout,
			WriteTimeout: timeout,
		},
		base64: encoders.Base64Encoder{},
		parent: parent,
	}
}

type GenericResolver struct {
	address   string
	retries   int
	retryWait time.Duration
	resolver  *dns.Client
	base64    encoders.Base64Encoder
	parent    string
}

func (r *GenericResolver) Address() string {
	return r.address
}

func (r *GenericResolver) A(domain string) ([]byte, time.Duration, error) {
	var resp []byte
	var rtt time.Duration
	var err error
	for attempt := 0; attempt < r.retries; attempt++ {
		resp, rtt, err = r.a(domain)
		if err == nil {
			break
		}
		log.Printf("[dns] error retrieving A records for '%s' using a(): %v (retry wait: %s)", domain, err, r.retryWait)
		time.Sleep(r.retryWait)
	}
	return resp, rtt, err
}

func (r *GenericResolver) a(domain string) ([]byte, time.Duration, error) {
	log.Printf("[dns] %s->A record of %s ?", r.address, domain)
	resp, rtt, err := r.localQuery(domain, dns.TypeA)
	if err != nil {
		log.Printf("[dns] error retrieving A records using localQuery() for '%s': %v", domain, err)
		return nil, rtt, err
	}
	if resp.Rcode != dns.RcodeSuccess {
		log.Printf("[dns] error response received when attempting to resolve A records for '%s', status: %v", domain, resp.Rcode)
		return nil, rtt, ErrInvalidRcode
	}
	records := []byte{}
	for _, answer := range resp.Answer {
		switch answer := answer.(type) {
		case *dns.A:
			log.Printf("[dns] answer (a): %v", answer.A)
			records = append(records, []byte(answer.A)...)
		}
	}
	return records, rtt, err
}

func (r *GenericResolver) AAAA(domain string) ([]byte, time.Duration, error) {
	var resp []byte
	var rtt time.Duration
	var err error
	for attempt := 0; attempt < r.retries; attempt++ {
		resp, rtt, err = r.aaaa(domain)
		if err == nil {
			break
		}
		log.Printf("[dns] query error when resolving AAAA records for '%s' using aaaa(): %v (retry wait: %s)", domain, err, r.retryWait)
		time.Sleep(r.retryWait)
	}
	return resp, rtt, err
}

func (r *GenericResolver) aaaa(domain string) ([]byte, time.Duration, error) {
	log.Printf("[dns] %s->AAAA record of %s ?", r.address, domain)
	resp, rtt, err := r.localQuery(domain, dns.TypeAAAA)
	if err != nil {
		log.Printf("[dns] error retrieving AAAA records using localQuery() for '%s': %v", domain, err)
		return nil, rtt, err
	}
	if resp.Rcode != dns.RcodeSuccess {
		log.Printf("[dns] error response received when attempting to resolve AAAA records for '%s', status: %v", domain, resp.Rcode)
		return nil, rtt, ErrInvalidRcode
	}
	records := make([]byte, 512)
	dataSize := uint32(0)

	if len(resp.Answer) > 0 {
		for _, answer := range resp.Answer {
			switch answer := answer.(type) {
			case *dns.AAAA:
				log.Printf("[dns] answer (aaaa): %v", answer.AAAA)

				chunkMeta := uint32(answer.Hdr.Ttl)
				chunkIdx := (chunkMeta & 0xff00) >> 8
				log.Printf("[dns] chunk idx: %d", chunkIdx)

				tempSize := chunkMeta & 0xff
				if dataSize != 0 {
					if tempSize != dataSize {
						log.Printf("[dns] inconsistent record size. should all be the same: %d", tempSize)
						return nil, rtt, ErrInvalidResponse
					}
				} else {
					dataSize = tempSize
				}

				copy(records[chunkIdx*16:], []byte(answer.AAAA))
			}
		}
	} else {
		log.Printf("[dns] answer (aaaa): no records returned")
	}

	data := []byte{}
	if dataSize > 0 {
		data = make([]byte, dataSize)
		copy(data, records[0:dataSize])
	}

	return data, rtt, err
}

func (r *GenericResolver) TXT(domain string) ([]byte, time.Duration, error) {
	var resp []byte
	var rtt time.Duration
	var err error
	for attempt := 0; attempt < r.retries; attempt++ {
		resp, rtt, err = r.txt(domain)
		if err == nil {
			break
		}
		log.Printf("[dns] error retrieving TXT records using txt() for '%s': %v (retry wait: %s)", domain, err, r.retryWait)
		time.Sleep(r.retryWait)
	}
	return resp, rtt, err
}

func (r *GenericResolver) txt(domain string) ([]byte, time.Duration, error) {
	resp, rtt, err := r.localQuery(domain, dns.TypeTXT)
	if err != nil {
		log.Printf("[dns] error retrieving TXT records using localQuery() for '%s': %v", domain, err)
		return nil, rtt, err
	}
	if resp.Rcode != dns.RcodeSuccess {
		log.Printf("[dns] error response received when attempting to resolve TXT records for '%s' using localQuery(), status: %v", domain, resp.Rcode)
		return nil, rtt, ErrInvalidRcode
	}

	records := ""
	data := []byte{}
	if len(resp.Answer) > 0 {
		for _, answer := range resp.Answer {
			switch answer := answer.(type) {
			case *dns.TXT:
				log.Printf("[dns] answer (txt): %v", answer.Txt)
				records += strings.Join(answer.Txt, "")
			}
		}
		if 0 < len(records) {
			data, err = r.base64.Decode([]byte(records))
			if err != nil {
				log.Printf("[dns] error base64-decoding TXT record response: %v", err)
				return nil, rtt, err
			}
		}
	} else {
		log.Printf("[dns] answer (txt): no records returned")
	}
	return data, rtt, err
}

func (r *GenericResolver) localQuery(qName string, qType uint16) (*dns.Msg, time.Duration, error) {
	msg := &dns.Msg{
		MsgHdr: dns.MsgHdr{
			Id:               headerID(),
			RecursionDesired: true,
			Opcode:           dns.OpcodeQuery,
		},
	}
	msg.SetQuestion(qName, qType)
	resp, rtt, err := r.resolver.Exchange(msg, r.address)
	log.Printf("[dns] rtt->%s %s (err: %v)", r.address, rtt, err)
	if err != nil {
		log.Printf("[dns] error resolving '%s': %v", qName, err)
		return nil, rtt, err
	}
	return resp, rtt, nil
}

func headerID() uint16 {
	buf := make([]byte, 2)
	rand.Read(buf)
	return binary.LittleEndian.Uint16(buf)
}
