//go:build !windows && !darwin && !linux

package wireguard


func WireguardConnect(_ string, _ uint16) (net.Conn, *device.Device, error) {
	return nil, nil, errors.New("{{if .Config.Debug}}WireguardConnect not implemented on this platform{{end}}")
}
