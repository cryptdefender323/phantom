// +build windows

package winhttp

import (
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	WINHTTP_AUTOPROXY_AUTO_DETECT = 0x00000001
	WINHTTP_AUTOPROXY_CONFIG_URL = 0x00000002
	WINHTTP_AUTO_DETECT_TYPE_DHCP = 0x00000001
	WINHTTP_AUTO_DETECT_TYPE_DNS_A = 0x00000002
	WINHTTP_ACCESS_TYPE_NO_PROXY = 0x00000001
)

type (
	Lpwstr    *uint16
	Dword     uint32
	HInternet uintptr
	Allocated interface {
		Free() error
	}
	AutoProxyOptions struct {
		DwFlags                Dword
		DwAutoDetectFlags      Dword
		LpszAutoConfigUrl      Lpwstr
		lpvReserved            uintptr
		dwReserved             uint32
		FAutoLogonIfChallenged bool
	}
	ProxyInfo struct {
		DwAccessType    Dword
		LpszProxy       Lpwstr
		LpszProxyBypass Lpwstr
	}
	CurrentUserIEProxyConfig struct {
		FAutoDetect       bool
		LpszAutoConfigUrl Lpwstr
		LpszProxy         Lpwstr
		LpszProxyBypass   Lpwstr
	}
)

func Open(pszAgentW Lpwstr, dwAccessType Dword, pszProxyW Lpwstr, pszProxyBypassW Lpwstr, dwFlags Dword) (HInternet, error) {
	openP, err := whd.FindProc("WinHttpOpen")
	if err != nil {
		return 0, err
	}
	r, _, err := openP.Call(
		uintptr(unsafe.Pointer(pszAgentW)),
		uintptr(dwAccessType),
		uintptr(unsafe.Pointer(pszProxyW)),
		uintptr(unsafe.Pointer(pszProxyBypassW)),
		uintptr(dwFlags),
	)
	if rNil(r) {
		return 0, err
	}
	return HInternet(r), nil
}

func CloseHandle(hInternet HInternet) error {
	closeHandleP, err := whd.FindProc("WinHttpCloseHandle")
	if err != nil {
		return err
	}
	r, _, err := closeHandleP.Call(uintptr(hInternet))
	if rTrue(r) {
		return nil
	}
	return err
}

func SetTimeouts(hInternet HInternet, nResolveTimeout int, nConnectTimeout int, nSendTimeout int, nReceiveTimeout int) error {
	setTimeoutsP, err := whd.FindProc("WinHttpSetTimeouts")
	if err != nil {
		return err
	}
	r, _, err := setTimeoutsP.Call(
		uintptr(hInternet),
		uintptr(nResolveTimeout),
		uintptr(nConnectTimeout),
		uintptr(nSendTimeout),
		uintptr(nReceiveTimeout))
	if rTrue(r) {
		return nil
	}
	return err
}

func GetProxyForUrl(hInternet HInternet, lpcwszUrl Lpwstr, pAutoProxyOptions *AutoProxyOptions) (*ProxyInfo, error) {
	getProxyForUrlP, err := whd.FindProc("WinHttpGetProxyForUrl")
	if err != nil {
		return nil, err
	}
	p := new(ProxyInfo)
	r, _, err := getProxyForUrlP.Call(
		uintptr(hInternet),
		uintptr(unsafe.Pointer(lpcwszUrl)),
		uintptr(unsafe.Pointer(pAutoProxyOptions)),
		uintptr(unsafe.Pointer(p)))
	if rTrue(r) {
		return p, nil
	}
	return nil, err
}

func GetIEProxyConfigForCurrentUser() (*CurrentUserIEProxyConfig, error) {
	getIEProxyConfigForCurrentUserP, err := whd.FindProc("WinHttpGetIEProxyConfigForCurrentUser")
	if err != nil {
		return nil, err
	}
	p := new(CurrentUserIEProxyConfig)
	r, _, err := getIEProxyConfigForCurrentUserP.Call(uintptr(unsafe.Pointer(p)))
	if rTrue(r) {
		return p, nil
	}
	return nil, err
}

func GetDefaultProxyConfiguration() (*ProxyInfo, error) {
	pInfo := new(ProxyInfo)
	getDefaultProxyConfigurationP, err := whd.FindProc("WinHttpGetDefaultProxyConfiguration")
	if err != nil {
		return nil, err
	}
	r, _, err := getDefaultProxyConfigurationP.Call(uintptr(unsafe.Pointer(pInfo)))
	if rTrue(r) {
		return pInfo, nil
	}
	return nil, err
}

func LpwstrToString(d Lpwstr) string {
	if d == nil {
		return ""
	}
	s := make([]uint16, 0, 256)
	p := uintptr(unsafe.Pointer(d))
	pMax := p + lpwstrMaxBytes
	for ; p < pMax; p += 2 {
		c := *(*uint16)(unsafe.Pointer(p))
		if c == 0 {
			return string(utf16.Decode(s))
		}
		s = append(s, c)
	}
	return ""
}

func StringToLpwstr(s string) *uint16 {
	if s == "" {
		return nil
	}
	r, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		return nil
	}
	return r
}

func (p *ProxyInfo) Free() error {
	if p == nil {
		return nil
	}
	rerr := globalFree(p.LpszProxy)
	if err := globalFree(p.LpszProxyBypass); rerr == nil && err != nil {
		rerr = err
	}
	return rerr
}

func (p *CurrentUserIEProxyConfig) Free() error {
	if p == nil {
		return nil
	}
	rerr := globalFree(p.LpszAutoConfigUrl)
	if err := globalFree(p.LpszProxy); rerr == nil && err != nil {
		rerr = err
	}
	if err := globalFree(p.LpszProxyBypass); rerr == nil && err != nil {
		rerr = err
	}
	return rerr
}


const lpwstrMaxBytes = 1024 * 512

var (
	kd  = syscall.MustLoadDLL("kernel32.dll")
	whd = syscall.MustLoadDLL("winhttp.dll")
)

func globalFree(hMem *uint16) error {
	if hMem == nil {
		return nil
	}
	globalFreeP, err := kd.FindProc("GlobalFree")
	if err != nil {
		return err
	}
	r, _, err := globalFreeP.Call(uintptr(unsafe.Pointer(hMem)))
	if rNil(r) {
		return nil
	}
	return err
}

func rNil(r uintptr) bool {
	return r == 0
}

func rTrue(r uintptr) bool {
	return r == 1
}
