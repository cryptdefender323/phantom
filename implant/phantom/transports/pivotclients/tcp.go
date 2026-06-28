package pivotclients


import (
	"errors"
	"net"
	"net/url"
	"sync"
	"time"
)

var (
	ErrFailedWrite = errors.New("write failed")

	defaultDeadline = time.Second * 10
)

func ParseTCPPivotOptions(uri *url.URL) *TCPPivotOptions {
	readDeadline, err := time.ParseDuration(uri.Query().Get("read-deadline"))
	if err != nil {
		readDeadline = defaultDeadline
	}
	writeDeadline, err := time.ParseDuration(uri.Query().Get("write-deadline"))
	if err != nil {
		writeDeadline = defaultDeadline
	}
	return &TCPPivotOptions{
		ReadDeadline:  readDeadline,
		WriteDeadline: writeDeadline,
	}
}

type TCPPivotOptions struct {
	ReadDeadline  time.Duration
	WriteDeadline time.Duration
}

func TCPPivotStartSession(peer string, opts *TCPPivotOptions) (*NetConnPivotClient, error) {
	conn, err := net.Dial("tcp", peer)
	if err != nil {
		return nil, err
	}
	pivot := &NetConnPivotClient{
		conn:       conn,
		readMutex:  &sync.Mutex{},
		writeMutex: &sync.Mutex{},

		readDeadline:  opts.ReadDeadline,
		writeDeadline: opts.WriteDeadline,
	}
	err = pivot.KeyExchange()
	if err != nil {
		conn.Close()
		return nil, err
	}
	return pivot, nil
}
