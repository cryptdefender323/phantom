package traffic_encoders


import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"testing"
	"time"

	implantEncoders "github.com/cryptdefender3232/phantom/implant/phantom/encoders/traffic"
	serverEncoders "github.com/cryptdefender3232/phantom/util/encoders/traffic"
)

//go:embed hex.wasm
var hexWASM []byte

func TestTrafficEncoderCompatibility_hex(t *testing.T) {


	implantSideHex, err := implantEncoders.CreateTrafficEncoder("hex", hexWASM, func(msg string) {
		t.Log(msg)
	})
	if err != nil {
		t.Fatal(err)
	}
	serverSideHex, err := serverEncoders.CreateTrafficEncoder("hex", hexWASM, func(msg string) {
		t.Log(msg)
	})
	if err != nil {
		t.Fatal(err)
	}

	data := make([]byte, 1024)
	_, err = rand.Read(data)
	if err != nil {
		t.Fatal(err)
	}
	encodedData, err := implantSideHex.Encode(data)
	if err != nil {
		t.Fatal(err)
	}
	decodedData, err := serverSideHex.Decode(encodedData)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, decodedData) {
		t.Fatal("Decoded data does not match original")
	}

	data = make([]byte, 1024)
	_, err = rand.Read(data)
	if err != nil {
		t.Fatal(err)
	}
	encodedData, err = serverSideHex.Encode(data)
	if err != nil {
		t.Fatal(err)
	}
	decodedData, err = implantSideHex.Decode(encodedData)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, decodedData) {
		t.Fatal("Decoded data does not match original")
	}
}

func TestHexPerformance(t *testing.T) {

	sizes := []int{1024, 1024 * 1024, 2 * 1024 * 1024, 4 * 1024 * 1024}

	for i := 0; i < len(sizes); i++ {
		originalValue := make([]byte, sizes[i])
		rand.Read(originalValue)
		stock := time.Now()
		encodedValue := hex.EncodeToString(originalValue)
		decodedValue, err := hex.DecodeString(encodedValue)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("Stock encoder took %v (%d bytes)", time.Since(stock), sizes[i])
		if !bytes.Equal(originalValue, decodedValue) {
			t.Fatalf("Expected %v but got %v", originalValue, decodedValue)
		}
	}

	for i := 0; i < len(sizes); i++ {
		encoder, err := serverEncoders.CreateTrafficEncoder("hex", hexWASM, func(msg string) {
			t.Log(msg)
		})
		if err != nil {
			t.Fatal(err)
		}
		defer encoder.Close()
		originalValue := make([]byte, sizes[i])
		rand.Read(originalValue)
		start := time.Now()
		encodedValue, err := encoder.Encode(originalValue)
		if err != nil {
			t.Fatal(err)
		}
		decodedValue, err := encoder.Decode(encodedValue)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("WASM Hex encoder took %v (%d bytes)", time.Since(start), sizes[i])
		if !bytes.Equal(originalValue, decodedValue) {
			t.Fatalf("Expected %v but got %v", originalValue, decodedValue)
		}
	}
}
