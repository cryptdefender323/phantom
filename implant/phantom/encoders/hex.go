package encoders


import "encoding/hex"

type HexEncoder struct{}

func (e HexEncoder) Encode(data []byte) ([]byte, error) {
	return []byte(hex.EncodeToString(data)), nil
}

func (e HexEncoder) Decode(data []byte) ([]byte, error) {
	return hex.DecodeString(string(data))
}
