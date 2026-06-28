package mtls



import (
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"reflect"
	"sync"
	"time"

	"log"

	"os"
	"strings"

	"github.com/cryptdefender3232/phantom/implant/phantom/cryptography"
	pb "github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"golang.org/x/crypto/blake2b"
	"google.golang.org/protobuf/proto"
)

var (
	PingInterval = 2 * time.Minute

	YamuxPreface = "MUX/1"

	caCertPEM = `{{.Build.MtlsCACert}}`

	keyPEM  = `{{.Build.MtlsKey}}`
	certPEM = `{{.Build.MtlsCert}}`
)

const mtlsEnvelopeSigningSeedPrefix = "env-signing-v1:"

var (
	envelopeSigningOnce  sync.Once
	envelopeSigningErr   error
	envelopeSigningKeyID uint64
	envelopeSigningPriv  ed25519.PrivateKey
)

func mtlsEnvelopeSigningKey() (ed25519.PrivateKey, uint64, error) {
	envelopeSigningOnce.Do(func() {
		peerKeyPair := cryptography.GetPeerAgeKeyPair()
		if peerKeyPair == nil || peerKeyPair.Private == "" || strings.Contains(peerKeyPair.Private, ".Build.PeerPrivateKey") {
			envelopeSigningErr = errors.New("[mtls] missing peer private key")
			return
		}

		seed := sha256.Sum256([]byte(mtlsEnvelopeSigningSeedPrefix + peerKeyPair.Private))
		envelopeSigningPriv = ed25519.NewKeyFromSeed(seed[:])

		pub := envelopeSigningPriv.Public().(ed25519.PublicKey)
		digest := blake2b.Sum256(pub)
		envelopeSigningKeyID = binary.LittleEndian.Uint64(digest[:8])
	})

	return envelopeSigningPriv, envelopeSigningKeyID, envelopeSigningErr
}

func isNilInterface(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.Interface, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}

func writeAll(w io.Writer, p []byte) error {
	for len(p) > 0 {
		n, err := w.Write(p)
		if err != nil {
			return err
		}
		if n <= 0 {
			return io.ErrShortWrite
		}
		p = p[n:]
	}
	return nil
}

func WriteEnvelope(w io.Writer, envelope *pb.Envelope) error {
	if envelope == nil {
		return errors.New("[mtls] nil envelope")
	}
	if isNilInterface(w) {
		return errors.New("[mtls] nil writer")
	}

	data, err := proto.Marshal(envelope)
	if err != nil {
		log.Print("Envelope marshaling error: ", err)
		return fmt.Errorf("[mtls] marshal envelope: %w", err)
	}

	signingKey, keyID, err := mtlsEnvelopeSigningKey()
	if err != nil {
		return fmt.Errorf("[mtls] envelope signing key: %w", err)
	}
	rawSigBuf := make([]byte, cryptography.RawSigSize)
	binary.LittleEndian.PutUint16(rawSigBuf[:2], cryptography.EdDSA)
	binary.LittleEndian.PutUint64(rawSigBuf[2:10], keyID)
	copy(rawSigBuf[10:], ed25519.Sign(signingKey, data))
	if werr := writeAll(w, rawSigBuf); werr != nil {
		return fmt.Errorf("[mtls] write raw signature: %w", werr)
	}

	var dataLengthBuf [4]byte
	binary.LittleEndian.PutUint32(dataLengthBuf[:], uint32(len(data)))
	if werr := writeAll(w, dataLengthBuf[:]); werr != nil {
		log.Print("Error writing data length: ", werr)
		return fmt.Errorf("[mtls] write data length: %w", werr)
	}
	if werr := writeAll(w, data); werr != nil {
		log.Print("Error writing data: ", werr)
		return fmt.Errorf("[mtls] write data: %w", werr)
	}
	return nil
}

func WritePing(w io.Writer) error {
	log.Print("Socket ping")

	pingBuf, _ := proto.Marshal(&pb.Ping{Nonce: 31337})
	envelope := pb.Envelope{
		Type: pb.MsgPing,
		Data: pingBuf,
	}
	return WriteEnvelope(w, &envelope)
}

func ReadEnvelope(r io.Reader) (*pb.Envelope, error) {
	rawSigBuf := make([]byte, cryptography.RawSigSize)
	dataLengthBuf := make([]byte, 4)
	if len(rawSigBuf) == 0 || len(dataLengthBuf) == 0 || r == nil {
		panic("[[GenerateCanary]]")
	}

	n, err := io.ReadFull(r, rawSigBuf)
	if err != nil || n != len(rawSigBuf) {
		log.Printf("Socket error (read raw signature): %v\n", err)
		return nil, err
	}

	n, err = io.ReadFull(r, dataLengthBuf)
	if err != nil || n != 4 {
		log.Printf("Socket error (read msg-length): %v\n", err)
		return nil, err
	}
	dataLength := int(binary.LittleEndian.Uint32(dataLengthBuf))

	if dataLength <= 0 {
		log.Printf("[pivot] read error: %s\n", err)
		return nil, errors.New("[mtls] zero data length")
	}

	dataBuf := make([]byte, dataLength)

	n, err = io.ReadFull(r, dataBuf)

	if err != nil || n != dataLength {
		log.Printf("Read error: %s\n", err)
		return nil, err
	}

	if !cryptography.MinisignVerifyRaw(dataBuf, rawSigBuf) {
		log.Printf("Invalid signature on mtls envelope")
		return nil, errors.New("[mtls] invalid signature")
	}

	envelope := &pb.Envelope{}
	err = proto.Unmarshal(dataBuf, envelope)
	if err != nil {
		log.Printf("Unmarshal envelope error: %v", err)
		return nil, err
	}

	return envelope, nil
}

func MtlsConnect(address string, port uint16) (*tls.Conn, error) {
	tlsConfig := getTLSConfig()
	connection, err := tls.Dial("tcp", fmt.Sprintf("%s:%d", address, port), tlsConfig)
	if err != nil {
		log.Printf("Unable to connect: %v", err)
		return nil, err
	}
	return connection, nil
}

func getTLSConfig() *tls.Config {

	certPEM, err := tls.X509KeyPair([]byte(certPEM), []byte(keyPEM))
	if err != nil {
		log.Printf("Cannot load phantom certificate: %v", err)
		os.Exit(5)
	}

	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM([]byte(caCertPEM))

	tlsConfig := &tls.Config{
		Certificates:       []tls.Certificate{certPEM},
		RootCAs:            caCertPool,
		InsecureSkipVerify: true,
		VerifyPeerCertificate: func(rawCerts [][]byte, verifiedChains [][]*x509.Certificate) error {
			return cryptography.RootOnlyVerifyCertificate(caCertPEM, rawCerts, verifiedChains)
		},
	}
	if cryptography.TLSKeyLogger != nil {
		tlsConfig.KeyLogWriter = cryptography.TLSKeyLogger
	}

	return tlsConfig
}

