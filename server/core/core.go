package core


import (
	"crypto/rand"
	"encoding/binary"
)

func EnvelopeID() int64 {
	randBuf := make([]byte, 8)
	rand.Read(randBuf)
	return int64(binary.LittleEndian.Uint64(randBuf))
}
