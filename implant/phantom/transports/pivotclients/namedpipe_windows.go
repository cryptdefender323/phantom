package pivotclients



import (
	"net/url"
	"strings"
	"sync"

	"log"

	"github.com/lesnuages/go-winio"
)

func NamedPipePivotStartSession(uri *url.URL, opts *NamedPipePivotOptions) (*NetConnPivotClient, error) {
	address := "\\\\" + uri.Hostname() + strings.Replace(uri.Path, "/", "\\", -1)
	log.Printf("Pivot named pipe address: %s", address)
	log.Printf("Options: %+v", opts)
	conn, err := winio.DialPipe(address, nil)
	if err != nil {
		log.Printf("Failed to connect to named pipe: %s", err)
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

