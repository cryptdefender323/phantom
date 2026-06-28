package encoders


import (
	"encoding/base32"
)

type Base32Encoder struct{}

const base32Alphabet = "ab1c2d3e4f5g6h7j8k9m0npqrtuvwxyz"

var phantomBase32 = base32.NewEncoding(base32Alphabet).WithPadding(base32.NoPadding)

func (e Base32Encoder) Encode(data []byte) ([]byte, error) {
	return []byte(phantomBase32.EncodeToString(data)), nil
}

func (e Base32Encoder) Decode(data []byte) ([]byte, error) {
	return phantomBase32.DecodeString(string(data))
}
