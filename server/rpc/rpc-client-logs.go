package rpc


import (
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"github.com/cryptdefender3232/phantom/protobuf/rpcpb"
	"github.com/cryptdefender3232/phantom/server/log"
	"github.com/cryptdefender3232/phantom/util"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrInvalidStreamName = status.Error(codes.InvalidArgument, "Invalid stream name")

	rpcClientLogs     = log.NamedLogger("rpc", "client-logs")
	streamNamePattern = regexp.MustCompile("^[a-z0-9_-]+$")
)

type LogStream struct {
	stream  string
	logFile *os.File
	lock    *sync.Mutex
	parts   int
}

func (l *LogStream) Write(data []byte) (int, error) {
	l.lock.Lock()
	defer l.lock.Unlock()
	n, err := l.logFile.Write(data)
	if err != nil {
		return n, err
	}
	l.logFile.Sync()
	fi, err := os.Stat(l.logFile.Name())
	if err != nil {
		return n, err
	}
	if fi.Size() > (1024 * 1024 * 50) {
		rpcClientLogs.Infof("Rotating client console log file: %s", l.logFile.Name())
		l.logFile.Close()
		l.parts++
		fileName := l.logFile.Name()
		partFileName := fileName + fmt.Sprintf(".part%d", l.parts)
		err = os.Rename(fileName, partFileName)
		if err != nil {
			return n, err
		}
		go gzipFile(partFileName)
		l.logFile, err = os.OpenFile(fileName, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o600)
		if err != nil {
			return n, err
		}
	}
	return n, err
}

func (rpc *Server) ClientLog(stream rpcpb.PhantomRPC_ClientLogServer) error {
	commonName := rpc.getClientCommonName(stream.Context())
	logsDir, err := getClientLogsDir(commonName)
	if err != nil {
		rpcClientLogs.Errorf("Failed to get client console log directory: %s", err)
		return rpcError(err)
	}
	streams := make(map[string]*LogStream)
	defer func() {
		for _, stream := range streams {
			rpcClientLogs.Infof("Closing client console log file: %s", stream.logFile.Name())
			stream.logFile.Close()
		}
	}()
	for {
		fromClient, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			rpcClientLogs.Errorf("Failed to receive client console log data: %s", err)
			return rpcError(err)
		}
		streamName := fromClient.GetStream()
		if _, ok := streams[streamName]; !ok {
			streams[streamName], err = openNewLogStream(logsDir, streamName)
			if err != nil {
				rpcClientLogs.Errorf("Failed to open client console log file: %s", err)
				return rpcError(err)
			}
		}
		rpcClientLogs.Debugf("Received %d bytes of client console log data for stream %s", len(fromClient.GetData()), streamName)
		streams[streamName].Write(fromClient.GetData())
	}
	return nil
}

func openNewLogStream(logsDir string, stream string) (*LogStream, error) {
	if !streamNamePattern.MatchString(stream) {
		return nil, ErrInvalidStreamName
	}
	stream = filepath.Base(stream)
	dateTime := time.Now().Format("2006-01-02_15-04-05")
	logPath := filepath.Join(logsDir, filepath.Base(fmt.Sprintf("%s_%s.log", stream, dateTime)))
	if _, err := os.Stat(logPath); err == nil {
		rpcClientLogs.Warnf("Client console log file already exists: %s", logPath)
		logPath = filepath.Join(logsDir, filepath.Base(fmt.Sprintf("%s_%s_%s.log", stream, dateTime, randomSuffix(6))))
	}
	logFile, err := os.OpenFile(logPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	return &LogStream{stream: stream, parts: 0, logFile: logFile, lock: &sync.Mutex{}}, nil
}

func randomSuffix(n int) string {
	letterRunes := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	buf := make([]rune, n)
	for i := range buf {
		buf[i] = letterRunes[util.Intn(len(letterRunes))]
	}
	return string(buf)
}

func getClientLogsDir(client string) (string, error) {
	parentLogDir := filepath.Join(log.GetLogDir(), "clients")
	if err := os.MkdirAll(parentLogDir, 0o700); err != nil {
		rpcClientLogs.Warnf("Failed to create client console log directory: %s", err)
		return "", err
	}
	logDir := filepath.Join(parentLogDir, filepath.Base(client))
	if err := os.MkdirAll(logDir, 0o700); err != nil {
		rpcClientLogs.Warnf("Failed to create client console log directory: %s", err)
		return "", err
	}
	return logDir, nil
}

func gzipFile(filePath string) {
	inputFile, err := os.Open(filePath)
	if err != nil {
		rpcClientLogs.Errorf("Failed to open client console log file: %s", err)
		return
	}
	defer inputFile.Close()
	outFile, err := os.OpenFile(filePath+".gz", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		rpcClientLogs.Errorf("Failed to open gz client console log file: %s", err)
		return
	}
	defer outFile.Close()

	gzWriter := gzip.NewWriter(outFile)
	defer gzWriter.Close()
	_, err = io.Copy(gzWriter, inputFile)
	if err != nil {
		rpcClientLogs.Errorf("Failed to gzip client console log file: %s", err)
		return
	}
	inputFile.Close()
	err = os.Remove(filePath)
	if err != nil {
		rpcClientLogs.Errorf("Failed to remove client console log file: %s", err)
		return
	}
}
