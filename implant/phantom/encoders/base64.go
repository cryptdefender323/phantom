package encoders

import "encoding/base64"


type Base64Encoder struct{}

var base64Alphabet = "a0b2c5def6hijklmnopqr_st-uvwxyzA1B3C4DEFGHIJKLM7NO9PQR8ST+UVWXYZ"
var phantomBase64 = base64.NewEncoding(base64Alphabet).WithPadding(base64.NoPadding)

func (e Base64Encoder) Encode(data []byte) ([]byte, error) {
	return []byte(phantomBase64.EncodeToString(data)), nil
}

func (e Base64Encoder) Decode(data []byte) ([]byte, error) {
	return phantomBase64.DecodeString(string(data))
}
