package encoders


import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"sync"
)

type Gzip struct{}

const DefaultMaxGzipDecodeLen = 2 * 1024 * 1024 * 1024

var gzipWriterPools = &sync.Pool{}

func init() {
	gzipWriterPools = &sync.Pool{
		New: func() interface{} {
			w, _ := gzip.NewWriterLevel(nil, gzip.BestSpeed)
			return w
		},
	}
}

func GzipBuf(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	gzipWriter := gzipWriterPools.Get().(*gzip.Writer)
	gzipWriter.Reset(&buf)
	gzipWriter.Write(data)
	gzipWriter.Close()
	gzipWriterPools.Put(gzipWriter)
	return buf.Bytes(), nil
}

func GzipBufBestCompression(data []byte) []byte {
	gzipWriter, _ := gzip.NewWriterLevel(nil, gzip.BestSpeed)
	var buf bytes.Buffer
	gzipWriter.Reset(&buf)
	gzipWriter.Write(data)
	gzipWriter.Close()
	return buf.Bytes()
}

func GunzipBuf(data []byte) []byte {
	zip, _ := gzip.NewReader(bytes.NewBuffer(data))
	var buf bytes.Buffer
	buf.ReadFrom(zip)
	return buf.Bytes()
}

func (g Gzip) Encode(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	gzipWriter := gzipWriterPools.Get().(*gzip.Writer)
	gzipWriter.Reset(&buf)
	gzipWriter.Write(data)
	gzipWriter.Close()
	gzipWriterPools.Put(gzipWriter)
	return buf.Bytes(), nil
}

func (g Gzip) Decode(data []byte) ([]byte, error) {
	return g.DecodeWithMaxLen(data, DefaultMaxGzipDecodeLen)
}

func (g Gzip) DecodeWithMaxLen(data []byte, maxLen int64) ([]byte, error) {
	if maxLen < 0 {
		return nil, fmt.Errorf("invalid max decode length: %d", maxLen)
	}

	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	limitedReader := &io.LimitedReader{
		R: reader,
		N: maxLen + 1,
	}

	var buf bytes.Buffer
	_, err = buf.ReadFrom(limitedReader)
	if err != nil {
		return nil, err
	}
	if limitedReader.N == 0 {
		return nil, fmt.Errorf("gzip decoded payload exceeds %d bytes", maxLen)
	}
	return buf.Bytes(), nil
}
