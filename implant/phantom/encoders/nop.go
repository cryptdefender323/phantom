package encoders


type NoEncoder struct{}

func (n NoEncoder) Encode(data []byte) ([]byte, error) {
	return data, nil
}

func (n NoEncoder) Decode(data []byte) ([]byte, error) {
	return data, nil
}
