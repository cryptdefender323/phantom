package c2


import (
	"bufio"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"

	consts "github.com/cryptdefender3232/phantom/client/constants"
	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/server/certs"
	"github.com/cryptdefender3232/phantom/server/core"
	serverCrypto "github.com/cryptdefender3232/phantom/server/cryptography"
	"github.com/cryptdefender3232/phantom/server/db"
	"github.com/cryptdefender3232/phantom/server/db/models"
	serverHandlers "github.com/cryptdefender3232/phantom/server/handlers"
	"github.com/cryptdefender3232/phantom/server/log"
	"github.com/cryptdefender3232/phantom/util/minisign"
	"github.com/hashicorp/yamux"
	"golang.org/x/crypto/blake2b"
	"google.golang.org/protobuf/proto"
)

const (
	defaultServerCert = ""

	ServerMaxMessageSize = (2 * 1024 * 1024 * 1024) - 1

	mtlsYamuxPreface = "MUX/1"

	mtlsYamuxMaxConcurrentStreams = 128
	mtlsYamuxMaxConcurrentSends   = 64
)

var (
	mtlsLog = log.NamedLogger("c2", consts.MtlsStr)

	mtlsYamuxPrefaceBytes = []byte(mtlsYamuxPreface)

	mtlsImplantSigKeyCache sync.Map
)

const mtlsEnvelopeSigningSeedPrefix = "env-signing-v1:"

func deriveImplantSigningKey(peerPrivateKey string) (uint64, ed25519.PublicKey, error) {
	if peerPrivateKey == "" {
		return 0, nil, errors.New("[mtls] missing peer private key")
	}
	seed := sha256.Sum256([]byte(mtlsEnvelopeSigningSeedPrefix + peerPrivateKey))
	priv := ed25519.NewKeyFromSeed(seed[:])
	pub := priv.Public().(ed25519.PublicKey)
	digest := blake2b.Sum256(pub)
	keyID := binary.LittleEndian.Uint64(digest[:8])
	return keyID, pub, nil
}

func lookupImplantSigKey(keyID uint64) (ed25519.PublicKey, bool, error) {
	if cached, ok := mtlsImplantSigKeyCache.Load(keyID); ok {
		return cached.(ed25519.PublicKey), true, nil
	}

	builds := []*models.ImplantBuild{}
	if err := db.Session().Where(&models.ImplantBuild{}).Find(&builds).Error; err != nil {
		return nil, false, err
	}
	for _, build := range builds {
		buildKeyID, pub, err := deriveImplantSigningKey(build.PeerPrivateKey)
		if err != nil {
			continue
		}
		if buildKeyID == keyID {
			mtlsImplantSigKeyCache.Store(keyID, pub)
			return pub, false, nil
		}
	}
	return nil, false, errors.New("[mtls] unknown implant signature key")
}

func StartMutualTLSListener(bindIface string, port uint16) (net.Listener, error) {
	mtlsLog.Infof("Starting raw TCP/mTLS listener on %s:%d", bindIface, port)
	host := bindIface
	if host == "" {
		host = defaultServerCert
	}
	_, _, err := certs.GetCertificate(certs.MtlsServerCA, certs.ECCKey, host)
	if err != nil {
		certs.MtlsC2ServerGenerateECCCertificate(host)
	}
	tlsConfig := getServerTLSConfig(host)
	ln, err := tls.Listen("tcp", fmt.Sprintf("%s:%d", bindIface, port), tlsConfig)
	if err != nil {
		mtlsLog.Error(err)
		return nil, err
	}
	go acceptPhantomConnections(ln)
	return ln, nil
}

func acceptPhantomConnections(ln net.Listener) {
	defer recoverAndLogPanic(mtlsLog.Errorf, "mtls acceptPhantomConnections")

	for {
		conn, err := ln.Accept()
		if err != nil {
			if errType, ok := err.(*net.OpError); ok && errType.Op == "accept" {
				break
			}
			mtlsLog.Errorf("Accept failed: %v", err)
			continue
		}
		go handlePhantomConnection(conn)
	}
}

func handlePhantomConnection(conn net.Conn) {
	defer recoverAndLogPanic(mtlsLog.Errorf, "mtls handlePhantomConnection")

	mtlsLog.Infof("Accepted incoming connection: %s", conn.RemoteAddr())
	implantConn := core.NewImplantConnection(consts.MtlsStr, conn.RemoteAddr().String())

	defer func() {
		mtlsLog.Debugf("mtls connection closing")
		conn.Close()
		implantConn.Cleanup()
	}()

	br := bufio.NewReader(conn)
	bufferedConn := &mtlsBufferedConn{Conn: conn, r: br}

	preface, err := br.Peek(len(mtlsYamuxPrefaceBytes))
	if err == nil && bytes.Equal(preface, mtlsYamuxPrefaceBytes) {
		if _, err := br.Discard(len(mtlsYamuxPrefaceBytes)); err != nil {
			mtlsLog.Errorf("Failed to discard yamux preface: %v", err)
			return
		}
		handlePhantomConnectionYamux(bufferedConn, implantConn)
		return
	}
	mtlsLog.Warnf("Rejecting legacy mtls connection (missing yamux preface) from %s", conn.RemoteAddr())
}

type mtlsBufferedConn struct {
	net.Conn
	r *bufio.Reader
}

func (c *mtlsBufferedConn) Read(p []byte) (int, error) {
	return c.r.Read(p)
}

func handlePhantomConnectionYamux(conn net.Conn, implantConn *core.ImplantConnection) {
	defer recoverAndLogPanic(mtlsLog.Errorf, "mtls handlePhantomConnectionYamux")

	session, err := yamux.Server(conn, nil)
	if err != nil {
		mtlsLog.Errorf("Failed to initialize yamux session: %v", err)
		return
	}
	defer session.Close()

	done := make(chan struct{})
	var doneOnce sync.Once
	closeDone := func() {
		doneOnce.Do(func() {
			close(done)
			session.Close()
		})
	}

	streamSem := make(chan struct{}, mtlsYamuxMaxConcurrentStreams)
	sendSem := make(chan struct{}, mtlsYamuxMaxConcurrentSends)
	handlers := serverHandlers.GetHandlers()

	go func() {
		defer closeDone()
		defer recoverAndLogPanic(mtlsLog.Errorf, "mtls yamux accept loop")
		for {
			stream, err := session.Accept()
			if err != nil {
				if !errors.Is(err, io.EOF) {
					mtlsLog.Errorf("yamux accept error: %v", err)
				}
				return
			}

			select {
			case streamSem <- struct{}{}:
			case <-done:
				stream.Close()
				return
			}

			go func(stream net.Conn) {
				defer func() {
					<-streamSem
				}()
				defer recoverAndLogPanic(mtlsLog.Errorf, "mtls yamux stream")
				defer stream.Close()

				envelope, err := socketReadEnvelope(stream)
				if err != nil {
					mtlsLog.Errorf("Stream read error %v", err)
					closeDone()
					return
				}
				implantConn.UpdateLastMessage()

				if envelope.ID != 0 {
					implantConn.RespMutex.RLock()
					resp, ok := implantConn.Resp[envelope.ID]
					implantConn.RespMutex.RUnlock()
					if ok {
						resp <- envelope
					}
					return
				}

				if handler, ok := handlers[envelope.Type]; ok {
					mtlsLog.Debugf("Received new mtls message type %d, data: %s", envelope.Type, envelope.Data)
					go func(envelope *phantompb.Envelope) {
						defer recoverAndLogPanic(mtlsLog.Errorf, "mtls message handler")

						respEnvelope := handler(implantConn, envelope.Data)
						if respEnvelope != nil {
							implantConn.Send <- respEnvelope
						}
					}(envelope)
				}
			}(stream)
		}
	}()

	go func() {
		defer closeDone()
		defer recoverAndLogPanic(mtlsLog.Errorf, "mtls yamux sender loop")
		for {
			select {
			case envelope := <-implantConn.Send:
				select {
				case sendSem <- struct{}{}:
				case <-done:
					return
				}

				go func(envelope *phantompb.Envelope) {
					defer func() {
						<-sendSem
					}()
					defer recoverAndLogPanic(mtlsLog.Errorf, "mtls yamux sender stream")

					stream, err := session.Open()
					if err != nil {
						mtlsLog.Errorf("yamux open stream error: %v", err)
						closeDone()
						return
					}
					defer stream.Close()

					if err := socketWriteEnvelope(stream, envelope); err != nil {
						mtlsLog.Errorf("Stream write failed %v", err)
						closeDone()
						return
					}
				}(envelope)

			case <-done:
				return
			}
		}
	}()

	<-done
}

func socketWriteEnvelope(connection net.Conn, envelope *phantompb.Envelope) error {
	data, err := proto.Marshal(envelope)
	if err != nil {
		mtlsLog.Errorf("Envelope marshaling error: %v", err)
		return err
	}

	rawSig := minisign.SignRawBuf(*serverCrypto.MinisignServerPrivateKey(), data)
	if _, err := connection.Write(rawSig[:]); err != nil {
		return err
	}

	dataLengthBuf := new(bytes.Buffer)
	if err := binary.Write(dataLengthBuf, binary.LittleEndian, uint32(len(data))); err != nil {
		mtlsLog.Errorf("Envelope marshaling error: %v", err)
		return err
	}
	if _, err := connection.Write(dataLengthBuf.Bytes()); err != nil {
		return err
	}
	if _, err := connection.Write(data); err != nil {
		return err
	}
	return nil
}

func socketReadEnvelope(connection net.Conn) (*phantompb.Envelope, error) {
	rawSigBuf := make([]byte, minisign.RawSigSize)
	dataLengthBuf := make([]byte, 4)
	n, err := io.ReadFull(connection, rawSigBuf)
	if err != nil || n != len(rawSigBuf) {
		mtlsLog.Errorf("Socket error (read raw signature): %v", err)
		return nil, err
	}

	n, err = io.ReadFull(connection, dataLengthBuf)
	if err != nil || n != 4 {
		mtlsLog.Errorf("Socket error (read msg-length): %v", err)
		return nil, err
	}

	dataLength := int(binary.LittleEndian.Uint32(dataLengthBuf))
	if dataLength <= 0 || ServerMaxMessageSize < dataLength {
		mtlsLog.Printf("[pivot] read error: %s\n", err)
		return nil, errors.New("[pivot] invalid data length")
	}

	dataBuf, err := readSocketEnvelopeData(connection, dataLength, socketEnvelopeDiskSpoolThreshold)
	if err != nil {
		mtlsLog.Errorf("Socket error (read data): %v", err)
		return nil, err
	}

	algorithm := binary.LittleEndian.Uint16(rawSigBuf[:2])
	if algorithm != minisign.EdDSA {
		return nil, errors.New("[mtls] unsupported signature algorithm")
	}
	keyID := binary.LittleEndian.Uint64(rawSigBuf[2:10])

	pubKey, _, err := lookupImplantSigKey(keyID)
	if err != nil {
		return nil, err
	}
	signature := rawSigBuf[10:]
	if !ed25519.Verify(pubKey, dataBuf, signature) {
		return nil, errors.New("[mtls] invalid signature")
	}

	envelope := &phantompb.Envelope{}
	err = proto.Unmarshal(dataBuf, envelope)
	if err != nil {
		mtlsLog.Errorf("Un-marshaling envelope error: %v", err)
		return nil, err
	}
	return envelope, nil
}

func getServerTLSConfig(host string) *tls.Config {

	mtlsCACert, _, err := certs.GetCertificateAuthority(certs.MtlsImplantCA)
	if err != nil {
		mtlsLog.Fatalf("Failed to find ca type (%s)", certs.MtlsImplantCA)
	}
	mtlsCACertPool := x509.NewCertPool()
	mtlsCACertPool.AddCert(mtlsCACert)

	certPEM, keyPEM, err := certs.GetECCCertificate(certs.MtlsServerCA, host)
	if err != nil {
		mtlsLog.Errorf("Failed to generate or fetch certificate %s", err)
		return nil
	}

	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		mtlsLog.Fatalf("Error loading server certificate: %v", err)
	}

	tlsConfig := &tls.Config{
		RootCAs:      mtlsCACertPool,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    mtlsCACertPool,
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS13,
	}
	if certs.TLSKeyLogger != nil {
		tlsConfig.KeyLogWriter = certs.TLSKeyLogger
	}
	return tlsConfig
}
