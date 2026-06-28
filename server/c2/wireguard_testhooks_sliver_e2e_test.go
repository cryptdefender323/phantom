//go:build server && go_sqlite && phantom_e2e

package c2

import "net"

func HandleWGPhantomConnectionForTest(conn net.Conn) {
	handleWGPhantomConnection(conn)
}
