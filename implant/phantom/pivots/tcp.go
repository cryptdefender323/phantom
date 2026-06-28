package pivots


import (
	"net"
	"sync"
	"time"

	"log"

	pb "github.com/cryptdefender3232/phantom/protobuf/phantompb"
)

var (
	tcpPivotReadDeadline  = 10 * time.Second
	tcpPivotWriteDeadline = 10 * time.Second
)

func CreateTCPPivotListener(address string, upstream chan<- *pb.Envelope, opts ...bool) (*PivotListener, error) {
	log.Printf("Starting TCP pivot listener on %s", address)
	ln, err := net.Listen("tcp", address)
	if err != nil {
		log.Printf("[tcp-pivot] listener error: %s", err)
		return nil, err
	}
	pivotListener := &PivotListener{
		ID:               ListenerID(),
		Type:             pb.PivotType_TCP,
		Listener:         ln,
		PivotConnections: &sync.Map{},
		BindAddress:      address,
		Upstream:         upstream,
	}
	return pivotListener, nil
}
