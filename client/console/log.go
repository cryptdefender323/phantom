package console


import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/cryptdefender3232/phantom/client/assets"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"
	"github.com/cryptdefender3232/phantom/protobuf/rpcpb"
	"github.com/moloch--/asciicast"
	"golang.org/x/exp/slog"
	"golang.org/x/term"
)

const (
	stdoutSyncMarkerSize = 16
	stdoutSyncWait       = 2 * time.Second
)

type ConsoleClientLogger struct {
	name   string
	Stream rpcpb.PhantomRPC_ClientLogClient
}

func (l *ConsoleClientLogger) Write(buf []byte) (int, error) {
	err := l.Stream.Send(&clientpb.ClientLogData{
		Stream: l.name,
		Data:   buf,
	})
	return len(buf), err
}

type optionalRemoteWriter struct {
	mu sync.RWMutex
	w  io.Writer
}

func (o *optionalRemoteWriter) Set(w io.Writer) {
	o.mu.Lock()
	o.w = w
	o.mu.Unlock()
}

func (o *optionalRemoteWriter) Write(buf []byte) (int, error) {
	o.mu.RLock()
	w := o.w
	o.mu.RUnlock()
	if w != nil {
		_, _ = w.Write(buf)
	}
	return len(buf), nil
}

func (con *PhantomClient) ensureJSONRemoteWriter() {
	con.connMu.Lock()
	defer con.connMu.Unlock()

	if con.jsonRemoteWriter == nil {
		con.jsonRemoteWriter = &optionalRemoteWriter{}
	}
}

func (con *PhantomClient) ensureAsciicastRemoteWriter() {
	con.connMu.Lock()
	defer con.connMu.Unlock()

	if con.asciicastRemoteWriter == nil {
		con.asciicastRemoteWriter = &optionalRemoteWriter{}
	}
}

func (con *PhantomClient) refreshRemoteLogStreamsLocked() {
	if con.jsonRemoteWriter == nil && con.asciicastRemoteWriter == nil {
		return
	}
	rpc := con.backgroundRPCClientLocked()
	if rpc == nil {
		con.setRemoteLogStreamsLocked(nil, nil)
		return
	}

	var jsonStream *ConsoleClientLogger
	var asciicastStream *ConsoleClientLogger

	if con.jsonRemoteWriter != nil {
		s, err := con.clientLogStream(rpc, "json")
		if err != nil {
			log.Printf("Could not get client json log stream: %s", err)
		} else {
			jsonStream = s
		}
	}
	if con.asciicastRemoteWriter != nil {
		s, err := con.clientLogStream(rpc, "asciicast")
		if err != nil {
			log.Printf("Could not get client asciicast log stream: %s", err)
		} else {
			asciicastStream = s
		}
	}

	con.setRemoteLogStreamsLocked(jsonStream, asciicastStream)
}

func (con *PhantomClient) setRemoteLogStreamsLocked(jsonStream, asciicastStream *ConsoleClientLogger) {
	if con.jsonRemoteWriter != nil {
		con.jsonRemoteWriter.Set(nil)
	}
	if con.asciicastRemoteWriter != nil {
		con.asciicastRemoteWriter.Set(nil)
	}

	if con.jsonRemoteStream != nil {
		_ = con.jsonRemoteStream.CloseSend()
		con.jsonRemoteStream = nil
	}
	if con.asciicastRemoteStream != nil {
		_ = con.asciicastRemoteStream.CloseSend()
		con.asciicastRemoteStream = nil
	}

	if jsonStream != nil && con.jsonRemoteWriter != nil {
		con.jsonRemoteWriter.Set(jsonStream)
		con.jsonRemoteStream = jsonStream.Stream
	}
	if asciicastStream != nil && con.asciicastRemoteWriter != nil {
		con.asciicastRemoteWriter.Set(asciicastStream)
		con.asciicastRemoteStream = asciicastStream.Stream
	}
}

func (con *PhantomClient) ClientLogStream(name string) (*ConsoleClientLogger, error) {
	con.connMu.Lock()
	rpc := con.backgroundRPCClientLocked()
	con.connMu.Unlock()
	if rpc == nil {
		return nil, fmt.Errorf("no RPC connection available for client log stream %q", name)
	}
	return con.clientLogStream(rpc, name)
}

func (con *PhantomClient) clientLogStream(rpc rpcpb.PhantomRPCClient, name string) (*ConsoleClientLogger, error) {
	stream, err := rpc.ClientLog(context.Background())
	if err != nil {
		return nil, err
	}
	return &ConsoleClientLogger{name: name, Stream: stream}, nil
}

func (con *PhantomClient) setupLogger(writers ...io.Writer) {
	logWriter := io.MultiWriter(writers...)
	jsonOptions := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}
	con.jsonHandler = slog.NewJSONHandler(logWriter, jsonOptions)

	con.connMu.Lock()
	defer con.connMu.Unlock()
	if !con.logCommandHookApplied {
		con.App.PreCmdRunLineHooks = append(con.App.PreCmdRunLineHooks, con.logCommand)
		con.logCommandHookApplied = true
	}
}

func (con *PhantomClient) logCommand(args []string) ([]string, error) {
	if len(args) == 0 {
		return args, nil
	}
	logger := slog.New(con.jsonHandler).With(slog.String("type", "command"))

	if session := con.ActiveTarget.GetSession(); session != nil {
		logger = logger.With(
			slog.String("id", session.ID),
			slog.String("name", session.Name),
			slog.String("hostname", session.Hostname),
			slog.String("username", session.Username),
		)
	} else if beacon := con.ActiveTarget.GetBeacon(); beacon != nil {
		logger = logger.With(
			slog.String("id", beacon.ID),
			slog.String("name", beacon.Name),
			slog.String("hostname", beacon.Hostname),
			slog.String("username", beacon.Username),
		)
	}

	logger.Debug(strings.Join(args, " "))
	return args, nil
}

func (con *PhantomClient) setupAsciicastRecord(logFile *os.File, server io.Writer) {
	x, y, err := term.GetSize(int(os.Stdin.Fd()))
	if err != nil {
		x, y = 80, 80
	}

	destinations := io.MultiWriter(logFile, server)

	encoder := asciicast.NewEncoder(destinations, x, y)
	encoder.WriteHeader()

	out := os.Stdout
	mw := io.MultiWriter(out, encoder)

	r, w, _ := os.Pipe()

	os.Stdout = w
	os.Stderr = w

	marker := make([]byte, stdoutSyncMarkerSize)
	if _, err := rand.Read(marker); err != nil {
		copy(marker, []byte(fmt.Sprintf("phantom-sync-%d", time.Now().UnixNano())))
	}

	done := make(chan struct{})
	con.stdoutPipeWriter = w
	con.stdoutPipeDone = done
	con.stdoutSyncMarker = marker
	con.stdoutSyncAcks = map[uint64]chan struct{}{}

	go con.copyStdoutPipe(r, mw, done)
}

func buildStdoutSyncFrame(marker []byte, seq uint64) []byte {
	frame := make([]byte, len(marker)*2+8)
	copy(frame, marker)
	binary.BigEndian.PutUint64(frame[len(marker):], seq)
	copy(frame[len(marker)+8:], marker)
	return frame
}

func pendingMarkerPrefixLen(pending []byte, marker []byte) int {
	max := len(marker) - 1
	if max > len(pending) {
		max = len(pending)
	}
	for size := max; size > 0; size-- {
		if bytes.Equal(pending[len(pending)-size:], marker[:size]) {
			return size
		}
	}
	return 0
}

func drainStdoutPipeBuffer(dst io.Writer, pending []byte, marker []byte, ack func(uint64)) []byte {
	if len(pending) == 0 {
		return pending
	}
	if len(marker) == 0 {
		_, _ = dst.Write(pending)
		return pending[:0]
	}

	frameLen := len(marker)*2 + 8
	for {
		idx := bytes.Index(pending, marker)
		if idx == -1 {
			keep := pendingMarkerPrefixLen(pending, marker)
			flush := len(pending) - keep
			if flush > 0 {
				_, _ = dst.Write(pending[:flush])
				pending = pending[flush:]
			}
			return pending
		}

		if idx > 0 {
			_, _ = dst.Write(pending[:idx])
			pending = pending[idx:]
		}
		if len(pending) < frameLen {
			return pending
		}
		if bytes.Equal(pending[len(marker)+8:frameLen], marker) {
			if ack != nil {
				ack(binary.BigEndian.Uint64(pending[len(marker) : len(marker)+8]))
			}
			pending = pending[frameLen:]
			continue
		}

		_, _ = dst.Write(pending[:1])
		pending = pending[1:]
	}
}

func (con *PhantomClient) copyStdoutPipe(src *os.File, dst io.Writer, done chan struct{}) {
	defer close(done)
	defer src.Close()

	readBuf := make([]byte, 4096)
	pending := make([]byte, 0, 4096)
	for {
		n, err := src.Read(readBuf)
		if n > 0 {
			pending = append(pending, readBuf[:n]...)
			pending = drainStdoutPipeBuffer(dst, pending, con.stdoutSyncMarker, con.ackStdoutSync)
		}
		if err != nil {
			break
		}
	}
	if len(pending) > 0 {
		_, _ = dst.Write(pending)
	}
}

func (con *PhantomClient) ackStdoutSync(seq uint64) {
	con.stdoutSyncAcksMu.Lock()
	ack := con.stdoutSyncAcks[seq]
	delete(con.stdoutSyncAcks, seq)
	con.stdoutSyncAcksMu.Unlock()

	if ack != nil {
		close(ack)
	}
}

func (con *PhantomClient) clearStdoutSync(seq uint64) {
	con.stdoutSyncAcksMu.Lock()
	delete(con.stdoutSyncAcks, seq)
	con.stdoutSyncAcksMu.Unlock()
}

func (con *PhantomClient) syncOutputHook() error {
	con.syncOutput()
	return nil
}

func (con *PhantomClient) syncOutput() {
	if con.stdoutPipeWriter == nil {
		_ = os.Stdout.Sync()
		return
	}
	if len(con.stdoutSyncMarker) == 0 {
		return
	}

	con.stdoutSyncMu.Lock()
	con.stdoutSyncSeq++
	seq := con.stdoutSyncSeq
	ack := make(chan struct{})
	con.stdoutSyncAcksMu.Lock()
	if con.stdoutSyncAcks == nil {
		con.stdoutSyncAcks = map[uint64]chan struct{}{}
	}
	con.stdoutSyncAcks[seq] = ack
	con.stdoutSyncAcksMu.Unlock()
	frame := buildStdoutSyncFrame(con.stdoutSyncMarker, seq)
	_, err := con.stdoutPipeWriter.Write(frame)
	con.stdoutSyncMu.Unlock()
	if err != nil {
		con.clearStdoutSync(seq)
		return
	}

	select {
	case <-ack:
	case <-time.After(stdoutSyncWait):
		con.clearStdoutSync(seq)
	}
}

func getConsoleLogFile() *os.File {
	logsDir := assets.GetConsoleLogsDir()
	dateTime := time.Now().Format("2006-01-02_15-04-05")
	logPath := filepath.Join(logsDir, fmt.Sprintf("%s.log", dateTime))
	logFile, err := os.OpenFile(logPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		log.Fatalf("Could not open log file: %s", err)
	}
	return logFile
}

func getConsoleAsciicastFile() *os.File {
	logsDir := assets.GetConsoleLogsDir()
	dateTime := time.Now().Format("2006-01-02_15-04-05")
	logPath := filepath.Join(logsDir, fmt.Sprintf("asciicast_%s.log", dateTime))
	logFile, err := os.OpenFile(logPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		log.Fatalf("Could not open log file: %s", err)
	}
	return logFile
}

func (con *PhantomClient) FlushOutput() {
	if con.stdoutPipeWriter == nil {
		_ = os.Stdout.Sync()
		return
	}

	con.stdoutPipeOnce.Do(func() {
		_ = con.stdoutPipeWriter.Close()
	})

	if con.stdoutPipeDone != nil {
		select {
		case <-con.stdoutPipeDone:
		case <-time.After(500 * time.Millisecond):
		}
	}
}


func (con *PhantomClient) PrintAsyncResponse(resp *commonpb.Response) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	beacon, err := con.Rpc.GetBeacon(ctx, &clientpb.Beacon{ID: resp.BeaconID})
	if err != nil {
		con.PrintWarnf("%s", err.Error())
		return
	}
	con.PrintInfof("Tasked beacon %s (%s)\n", beacon.Name, strings.Split(resp.TaskID, "-")[0])
}

func (con *PhantomClient) Printf(format string, args ...any) {
	logger := slog.NewLogLogger(con.jsonHandler, slog.LevelInfo)
	logger.Printf(format, args...)

	con.printf(format, args...)
}

func (con *PhantomClient) Println(args ...any) {
	logger := slog.New(con.jsonHandler)
	format := strings.Repeat("%s", len(args))
	logger.Info(fmt.Sprintf(format, args))
	con.printf(format+"\n", args...)
}

func (con *PhantomClient) PrintInfof(format string, args ...any) {
	logger := slog.New(con.jsonHandler)

	logger.Info(fmt.Sprintf(format, args...))

	con.printf(Clearln+Info+format, args...)
}

func (con *PhantomClient) PrintSuccessf(format string, args ...any) {
	logger := slog.New(con.jsonHandler)

	logger.Info(fmt.Sprintf(format, args...))

	con.printf(Clearln+Success+format, args...)
}

func (con *PhantomClient) PrintSuccess(args ...any) {
	if len(args) == 0 {
		con.PrintSuccessf("Success")
		return
	}
	con.PrintSuccessf("%s", fmt.Sprint(args...))
}

func (con *PhantomClient) PrintWarnf(format string, args ...any) {
	logger := slog.New(con.jsonHandler)

	logger.Warn(fmt.Sprintf(format, args...))

	con.printf(Clearln+"⚠️  "+format, args...)
}

func (con *PhantomClient) PrintErrorf(format string, args ...any) {
	logger := slog.New(con.jsonHandler)

	logger.Error(fmt.Sprintf(format, args...))

	con.printf(Clearln+Warn+format, args...)
}

func (con *PhantomClient) PrintEventInfof(format string, args ...any) {
	logger := slog.New(con.jsonHandler).With(slog.String("type", "event"))

	logger.Info(fmt.Sprintf(format, args...))

	con.printf(Clearln+"\r\n"+Info+format+"\r", args...)
}

func (con *PhantomClient) PrintEventErrorf(format string, args ...any) {
	logger := slog.New(con.jsonHandler).With(slog.String("type", "event"))

	logger.Error(fmt.Sprintf(format, args...))

	con.printf(Clearln+"\r\n"+Warn+format+"\r", args...)
}

func (con *PhantomClient) PrintEventSuccessf(format string, args ...any) {
	logger := slog.New(con.jsonHandler).With(slog.String("type", "event"))

	logger.Info(fmt.Sprintf(format, args...))

	con.printf(Clearln+"\r\n"+Success+format+"\r", args...)
}
