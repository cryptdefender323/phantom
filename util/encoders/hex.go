package encoders


import "encoding/hex"

type Hex struct{}

func (e Hex) Encode(data []byte) ([]byte, error) {
	return []byte(hex.EncodeToString(data)), nil
}

func (e Hex) Decode(data []byte) ([]byte, error) {
	return hex.DecodeString(string(data))
}
