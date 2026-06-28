package pivotclients


import (
	"net/url"
	"time"

	"log"
)

var (
	defaultNamedPipeDeadline = time.Second * 10
)

type NamedPipePivotOptions struct {
	Timeout       time.Duration
	ReadDeadline  time.Duration
	WriteDeadline time.Duration
}

func ParseNamedPipePivotOptions(uri *url.URL) *NamedPipePivotOptions {
	opts := &NamedPipePivotOptions{}
	if readDeadline, err := time.ParseDuration(uri.Query().Get("read-deadline")); err == nil {
		opts.ReadDeadline = readDeadline
	} else {
		if uri.Query().Get("read-deadline") != "" {
			log.Printf("failed to parse read-deadline: %s", err)
		}
		opts.ReadDeadline = defaultNamedPipeDeadline
	}
	if writeDeadline, err := time.ParseDuration(uri.Query().Get("write-deadline")); err == nil {
		opts.WriteDeadline = writeDeadline
	} else {
		if uri.Query().Get("write-deadline") != "" {
			log.Printf("failed to parse write-deadline: %s", err)
		}
		opts.WriteDeadline = defaultNamedPipeDeadline
	}

	if timeout, err := time.ParseDuration(uri.Query().Get("timeout")); err == nil {
		opts.Timeout = timeout
	} else {
		if uri.Query().Get("timeout") != "" {
			log.Printf("failed to parse timeout: %s", err)
		}
		opts.Timeout = defaultNamedPipeDeadline
	}

	return opts
}
