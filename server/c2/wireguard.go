package c2


import (
	"bufio"
	"bytes"
	"crypto/ed25519"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"strings"
	"sync"

	"github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/cryptdefender3232/phantom/server/certs"
	"github.com/cryptdefender3232/phantom/server/core"
	serverCrypto "github.com/cryptdefender3232/phantom/server/cryptography"
	"github.com/cryptdefender3232/phantom/server/generate"
	serverHandlers "github.com/cryptdefender3232/phantom/server/handlers"
	"github.com/cryptdefender3232/phantom/server/log"
	"github.com/cryptdefender3232/phantom/server/netstack"
	"github.com/cryptdefender3232/phantom/util/minisign"
	"github.com/hashicorp/yamux"
	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"google.golang.org/protobuf/proto"
)

var (
	wgLog = log.NamedLogger("c2", "wg")
	tunIP = certs.C2WireGuardServerIP
)

const (
	wgYamuxPreface = mtlsYamuxPreface
)

var (
	wgYamuxPrefaceBytes = []byte(wgYamuxPreface)
)

func StartWGListener(port uint16, netstackPort uint16, keyExchangeListenPort uint16) (net.Listener, *device.Device, *bytes.Buffer, error) {
	wgLog.Infof("Starting Wireguard listener on port: %d", port)

	tun, tNet, err := netstack.CreateNetTUN(
		[]netip.Addr{netip.MustParseAddr(tunIP)},
		[]netip.Addr{netip.MustParseAddr("127.0.0.1")},
		1420,
	)
	if err != nil {
		wgLog.Errorf("CreateNetTUN failed: %v", err)
		return nil, nil, nil, err
	}

	tunIPAddr, err := netip.ParseAddr(tunIP)
	if err != nil {
		wgLog.Errorf("ParseAddr failed: %v", err)
		return nil, nil, nil, err
	}

	if err := tNet.AllowTCPPort(tunIPAddr, netstackPort); err != nil {
		wgLog.Errorf("AllowTCPPort failed for netstackPort: %v", err)
		return nil, nil, nil, err
	}

	if err := tNet.AllowTCPPort(tunIPAddr, keyExchangeListenPort); err != nil {
		wgLog.Errorf("AllowTCPPort failed for keyExchangeListenPort: %v", err)
		return nil, nil, nil, err
	}

	privateKey, _, err := certs.GetWGServerKeys()

	if err != nil {
		isPeer := false
		privateKey, _, err = certs.GenerateWGKeys(isPeer, "")
		if err != nil {
			return nil, nil, nil, err
		}
	}

	dev := device.NewDevice(tun, conn.NewDefaultBind(), device.NewLogger(device.LogLevelSilent, "[c2/wg] "))

	wgConf := bytes.NewBuffer(nil)
	fmt.Fprintf(wgConf, "private_key=%s\n", privateKey)
	fmt.Fprintf(wgConf, "listen_port=%d\n", port)

	peers, err := certs.GetWGPeers()
	if err != nil && err != certs.ErrWGPeerDoesNotExist {
		return nil, nil, nil, err
	}

	validPeerCount := 0
	for k, v := range peers {
		tunPeerIP := strings.TrimSpace(v)
		if tunPeerIP == "" {
			wgLog.Warnf("Skipping wireguard peer %q with empty tunnel IP in the database", k)
			continue
		}
		if _, err := netip.ParseAddr(tunPeerIP); err != nil {
			wgLog.Warnf("Skipping wireguard peer %q with invalid tunnel IP %q: %v", k, tunPeerIP, err)
			continue
		}
		validPeerCount++
		fmt.Fprintf(wgConf, "public_key=%s\n", k)
		fmt.Fprintf(wgConf, "allowed_ip=%s/32\n", tunPeerIP)
	}

	if err := dev.IpcSetOperation(bufio.NewReader(wgConf)); err != nil {
		return nil, nil, nil, fmt.Errorf("failed to apply wireguard interface config (%d valid peer entries): %w", validPeerCount, err)
	}

	err = dev.Up()
	if err != nil {
		wgLog.Errorf("Could not set up the device: %v", err)
		return nil, nil, nil, err
	}

	keyExchangeListener, err := tNet.ListenTCP(&net.TCPAddr{IP: net.ParseIP(tunIP), Port: int(keyExchangeListenPort)})
	if err != nil {
		wgLog.Errorf("Failed to setup up wg key exchange listener: %v", err)
		return nil, nil, nil, err
	}
	wgLog.Printf("Successfully setup up wg key exchange listener")
	go acceptKeyExchangeConnection(keyExchangeListener)

	listener, err := tNet.ListenTCP(&net.TCPAddr{IP: net.ParseIP(tunIP), Port: int(netstackPort)})
	if err != nil {
		wgLog.Errorf("Failed to setup up wg phantom listener: %v", err)
		return nil, nil, nil, err
	}
	wgLog.Printf("Successfully setup up wg phantom listener")
	go acceptWGPhantomConnections(listener)
	return listener, dev, wgConf, nil
}

func acceptKeyExchangeConnection(ln net.Listener) {
	defer recoverAndLogPanic(wgLog.Errorf, "wireguard acceptKeyExchangeConnection")

	wgLog.Printf("Polling for connections to key exchange listener")
	for {
		conn, err := ln.Accept()
		if err != nil {
			if errType, ok := err.(*net.OpError); ok && errType.Op == "accept" {
				wgLog.Errorf("Accept failed: %v", err)
				break
			}
			wgLog.Errorf("Accept failed: %v", err)
			continue
		}
		wgLog.Infof("Accepted connection to wg key exchange listener: %s", conn.RemoteAddr())
		go handleKeyExchangeConnection(conn)
	}
}

func handleKeyExchangeConnection(conn net.Conn) {
	defer recoverAndLogPanic(wgLog.Errorf, "wireguard handleKeyExchangeConnection")

	wgLog.Infof("Handling connection to key exchange listener")

	defer conn.Close()
	ip, implantPrivKey, _, err := generate.GenerateUniqueWGPeerKeys()
	if err != nil {
		wgLog.Errorf("Failed to generate new wg keys: %s", err)
	}

	_, serverPubKey, err := certs.GetWGServerKeys()
	if err != nil {
		wgLog.Errorf("Failed to retrieve existing wg server keys: %s", err)
	} else {
		wgLog.Infof("Successfully generated new wg keys")
		message := implantPrivKey + "|" + serverPubKey + "|" + ip
		wgLog.Debugf("Sending new wg keys and IP: %s", message)
		conn.Write([]byte(message))
	}
}

func acceptWGPhantomConnections(ln net.Listener) {
	defer recoverAndLogPanic(wgLog.Errorf, "wireguard acceptWGPhantomConnections")

	for {
		conn, err := ln.Accept()
		if err != nil {
			if errType, ok := err.(*net.OpError); ok && errType.Op == "accept" {
				break
			}
			wgLog.Errorf("Accept failed: %v", err)
			continue
		}
		go handleWGPhantomConnection(conn)
	}
}

func handleWGPhantomConnection(conn net.Conn) {
	defer recoverAndLogPanic(wgLog.Errorf, "wireguard handleWGPhantomConnection")

	wgLog.Infof("Accepted incoming connection: %s", conn.RemoteAddr())

	implantConn := core.NewImplantConnection("wg", conn.RemoteAddr().String())
	defer func() {
		wgLog.Debugf("wireguard connection closing")
		implantConn.Cleanup()
		conn.Close()
	}()

	br := bufio.NewReader(conn)
	bufferedConn := &wgBufferedConn{Conn: conn, r: br}

	preface, err := br.Peek(len(wgYamuxPrefaceBytes))
	if err == nil && bytes.Equal(preface, wgYamuxPrefaceBytes) {
		if _, err := br.Discard(len(wgYamuxPrefaceBytes)); err != nil {
			wgLog.Errorf("Failed to discard yamux preface: %v", err)
			return
		}
		handleWGPhantomConnectionYamux(bufferedConn, implantConn)
		return
	}

	wgLog.Warnf("Rejecting legacy wireguard connection (missing yamux preface) from %s", conn.RemoteAddr())
}

type wgBufferedConn struct {
	net.Conn
	r *bufio.Reader
}

func (c *wgBufferedConn) Read(p []byte) (int, error) {
	return c.r.Read(p)
}

func handleWGPhantomConnectionYamux(conn net.Conn, implantConn *core.ImplantConnection) {
	defer recoverAndLogPanic(wgLog.Errorf, "wireguard handleWGPhantomConnectionYamux")

	session, err := yamux.Server(conn, nil)
	if err != nil {
		wgLog.Errorf("Failed to initialize yamux session: %v", err)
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
		defer recoverAndLogPanic(wgLog.Errorf, "wireguard yamux accept loop")
		for {
			stream, err := session.Accept()
			if err != nil {
				if !errors.Is(err, io.EOF) {
					wgLog.Errorf("yamux accept error: %v", err)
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
				defer recoverAndLogPanic(wgLog.Errorf, "wireguard yamux stream")
				defer stream.Close()

				envelope, err := socketWGReadEnvelope(stream)
				if err != nil {
					wgLog.Errorf("Stream read error %v", err)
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
					go func(envelope *phantompb.Envelope) {
						defer recoverAndLogPanic(wgLog.Errorf, "wireguard message handler")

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
		defer recoverAndLogPanic(wgLog.Errorf, "wireguard yamux sender loop")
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
					defer recoverAndLogPanic(wgLog.Errorf, "wireguard yamux sender stream")

					stream, err := session.Open()
					if err != nil {
						wgLog.Errorf("yamux open stream error: %v", err)
						closeDone()
						return
					}
					defer stream.Close()

					if err := socketWGWriteEnvelope(stream, envelope); err != nil {
						wgLog.Errorf("Stream write failed %v", err)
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

func socketWGWriteEnvelope(connection net.Conn, envelope *phantompb.Envelope) error {
	data, err := proto.Marshal(envelope)
	if err != nil {
		wgLog.Errorf("Envelope marshaling error: %v", err)
		return err
	}

	rawSig := minisign.SignRawBuf(*serverCrypto.MinisignServerPrivateKey(), data)
	if _, err := connection.Write(rawSig[:]); err != nil {
		return err
	}

	dataLengthBuf := new(bytes.Buffer)
	if err := binary.Write(dataLengthBuf, binary.LittleEndian, uint32(len(data))); err != nil {
		wgLog.Errorf("Envelope marshaling error: %v", err)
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

func socketWGReadEnvelope(connection net.Conn) (*phantompb.Envelope, error) {
	rawSigBuf := make([]byte, minisign.RawSigSize)

	dataLengthBuf := make([]byte, 4)

	n, err := io.ReadFull(connection, rawSigBuf)
	if err != nil || n != len(rawSigBuf) {
		wgLog.Errorf("Socket error (read raw signature): %v", err)
		return nil, err
	}

	n, err = io.ReadFull(connection, dataLengthBuf)

	if err != nil || n != 4 {
		wgLog.Errorf("Socket error (read msg-length): %v", err)
		return nil, err
	}
	dataLength := int(binary.LittleEndian.Uint32(dataLengthBuf))

	if dataLength <= 0 || ServerMaxMessageSize < dataLength {
		wgLog.Errorf("[wireguard] read error: %s\n", err)
		return nil, errors.New("[wireguard] zero data length")
	}

	dataBuf, err := readSocketEnvelopeData(connection, dataLength, socketEnvelopeDiskSpoolThreshold)
	if err != nil {
		wgLog.Errorf("Socket error (read data): %v", err)
		return nil, err
	}

	algorithm := binary.LittleEndian.Uint16(rawSigBuf[:2])
	if algorithm != minisign.EdDSA {
		return nil, errors.New("[wireguard] unsupported signature algorithm")
	}
	keyID := binary.LittleEndian.Uint64(rawSigBuf[2:10])

	pubKey, _, err := lookupImplantSigKey(keyID)
	if err != nil {
		return nil, err
	}
	signature := rawSigBuf[10:]
	if !ed25519.Verify(pubKey, dataBuf, signature) {
		return nil, errors.New("[wireguard] invalid signature")
	}

	envelope := &phantompb.Envelope{}
	err = proto.Unmarshal(dataBuf, envelope)
	if err != nil {
		wgLog.Errorf("Un-marshaling envelope error: %v", err)
		return nil, err
	}
	return envelope, nil
}
