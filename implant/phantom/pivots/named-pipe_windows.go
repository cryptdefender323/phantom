package pivots


import (
	"strings"
	"sync"
	"time"

	"log"

	pb "github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/lesnuages/go-winio"
)

const PipeAllowAllAccess = 0

var (
	namedpipePivotReadDeadline  = 10 * time.Second
	namedpipePivotWriteDeadline = 10 * time.Second
)

func CreateNamedPipePivotListener(address string, upstream chan<- *pb.Envelope, opts ...bool) (*PivotListener, error) {
	fullName := "\\\\.\\pipe\\" + strings.TrimPrefix(address, "\\\\.\\pipe\\")
	sd := ""
	if len(opts) > 0 {
		if opts[PipeAllowAllAccess] {
			sd = "D:(A;;0x1f019f;;;WD)"
		}
	}
	ln, err := winio.ListenPipe(fullName, &winio.PipeConfig{
		SecurityDescriptor: sd,
		RemoteClientMode:   true,
	})
	log.Printf("Listening on named pipe %s", fullName)
	if err != nil {
		return nil, err
	}
	pivotLn := &PivotListener{
		ID:               ListenerID(),
		Type:             pb.PivotType_NamedPipe,
		Listener:         ln,
		PivotConnections: &sync.Map{},
		BindAddress:      fullName,
		Upstream:         upstream,
		Options:          opts,
	}
	go namedPipeAcceptConnections(pivotLn)
	return pivotLn, nil
}

func namedPipeAcceptConnections(pivotListener *PivotListener) {
	for {
		conn, err := pivotListener.Listener.Accept()
		if err != nil {
			continue
		}
		pivotConn := &NetConnPivot{
			conn:          conn,
			readMutex:     &sync.Mutex{},
			writeMutex:    &sync.Mutex{},
			readDeadline:  namedpipePivotReadDeadline,
			writeDeadline: namedpipePivotWriteDeadline,
			upstream:      pivotListener.Upstream,
			Downstream:    make(chan *pb.Envelope),
		}
		go pivotConn.Start(pivotListener.PivotConnections)
	}
}
