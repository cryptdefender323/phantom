package pivotclients


import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"sync"
	"time"

	"log"

	consts "github.com/cryptdefender3232/phantom/implant/phantom/constants"
	"github.com/cryptdefender3232/phantom/implant/phantom/cryptography"
	"github.com/cryptdefender3232/phantom/implant/phantom/pivots"
	pb "github.com/cryptdefender3232/phantom/protobuf/phantompb"
	"github.com/gofrs/uuid"
	"google.golang.org/protobuf/proto"
)

type NetConnPivotClient struct {
	pivotSessionID  []byte
	conn            net.Conn
	readMutex       *sync.Mutex
	writeMutex      *sync.Mutex
	peerCipherCtx   *cryptography.CipherContext
	serverCipherCtx *cryptography.CipherContext

	readDeadline  time.Duration
	writeDeadline time.Duration
}

func (p *NetConnPivotClient) KeyExchange() error {
	err := p.peerKeyExchange()
	if err != nil {
		return err
	}
	log.Printf("[pivot] Peer key exchange successful")
	err = p.serverKeyExchange()
	if err != nil {
		return err
	}
	log.Printf("[pivot] Server key exchange successful")
	return nil
}

func (p *NetConnPivotClient) peerKeyExchange() error {
	pivotHello, _ := proto.Marshal(&pb.PivotHello{
		PublicKey:          []byte(cryptography.PeerAgePublicKey),
		PeerID:             pivots.MyPeerID,
		PublicKeySignature: cryptography.PeerAgePublicKeySignature,
	})

	p.conn.SetWriteDeadline(time.Now().Add(p.writeDeadline))
	p.write(pivotHello)
	p.conn.SetWriteDeadline(time.Time{})

	p.conn.SetReadDeadline(time.Now().Add(p.readDeadline))
	peerPublicKeyRaw, err := p.read()
	p.conn.SetReadDeadline(time.Time{})
	if err != nil {
		log.Printf("[pivot] Error reading peer public key: %v", err)
		return err
	}
	peerHello := &pb.PivotHello{}
	err = proto.Unmarshal(peerPublicKeyRaw, peerHello)
	if err != nil {
		log.Printf("[pivot] Error un-marshaling peer public key: %v", err)
		return err
	}
	peerSessionKey, err := cryptography.AgeDecryptFromPeer(peerHello.PublicKey, peerHello.PublicKeySignature, peerHello.SessionKey)
	if err != nil || len(peerSessionKey) != 32 {
		log.Printf("[pivot] Error decrypting session key: %v", err)
		return err
	}
	peerSessionKeyBuf := [32]byte{}
	copy(peerSessionKeyBuf[:], peerSessionKey)
	p.peerCipherCtx = cryptography.NewCipherContext(peerSessionKeyBuf)
	return nil
}

func (p *NetConnPivotClient) serverKeyExchange() error {
	serverSessionKey := cryptography.RandomSymmetricKey()
	p.serverCipherCtx = cryptography.NewCipherContext(serverSessionKey)
	ciphertext, err := cryptography.AgeKeyExToServer(serverSessionKey[:])
	if err != nil {
		return err
	}
	pivotServerKeyExchangeData, _ := proto.Marshal(&pb.PivotServerKeyExchange{
		OriginID:   pivots.MyPeerID,
		SessionKey: ciphertext,
	})
	peerEnvelopeData, _ := proto.Marshal(&pb.PivotPeerEnvelope{
		Peers: []*pb.PivotPeer{
			{PeerID: pivots.MyPeerID, Name: consts.PhantomName},
		},
		Type: pb.MsgPivotServerKeyExchange,
		Data: pivotServerKeyExchangeData,
	})
	pivotServerKeyExchangeEnvelope, _ := proto.Marshal(&pb.Envelope{
		Type: pb.MsgPivotPeerEnvelope,
		Data: peerEnvelopeData,
	})
	keyExchangeCiphertext, err := p.peerCipherCtx.Encrypt(pivotServerKeyExchangeEnvelope)
	if err != nil {
		return err
	}
	log.Printf("[pivot] my peer id: %d", pivots.MyPeerID)
	log.Printf("[pivot] Sending server key exchange ...")
	p.conn.SetWriteDeadline(time.Now().Add(p.writeDeadline))
	err = p.write(keyExchangeCiphertext)
	p.conn.SetWriteDeadline(time.Time{})
	if err != nil {
		return err
	}

	log.Printf("[pivot] Waiting for server key exchange response (5m) ...")
	p.conn.SetReadDeadline(time.Now().Add(5 * time.Minute))
	serverKeyExRespEnvelope, err := p.ReadEnvelope()
	p.conn.SetReadDeadline(time.Time{})
	if err != nil {
		return err
	}
	if serverKeyExRespEnvelope.Type != pb.MsgPivotServerKeyExchange {
		log.Printf("[pivot] Unexpected message type: %v", serverKeyExRespEnvelope.Type)
		return errors.New("server key exchange failure")
	}

	serverKeyExResp := &pb.PivotServerKeyExchange{}
	err = proto.Unmarshal(serverKeyExRespEnvelope.Data, serverKeyExResp)
	if err != nil {
		log.Printf("[pivot] Error un-marshaling server key exchange response: %v", err)
		return err
	}

	p.pivotSessionID = uuid.FromBytesOrNil(serverKeyExResp.SessionKey).Bytes()

	log.Printf("[pivot] Pivot session ID: %s",
		uuid.FromBytesOrNil(p.pivotSessionID).String(),
	)

	return nil
}

func (p *NetConnPivotClient) write(message []byte) error {
	p.writeMutex.Lock()
	defer p.writeMutex.Unlock()
	n, err := p.conn.Write(p.lengthOf(message))
	if err != nil {
		log.Printf("[pivot] Error writing message length: %v", err)
		return err
	}
	if n != 4 {
		log.Printf("[pivot] Error writing message length: %v", err)
		return ErrFailedWrite
	}

	total := 0
	for total < len(message) {
		n, err = p.conn.Write(message[total:])
		total += n
		if err != nil {
			log.Printf("[pivot] Error writing message: %v", err)
			return err
		}
	}
	return nil
}

func (p *NetConnPivotClient) read() ([]byte, error) {
	p.readMutex.Lock()
	defer p.readMutex.Unlock()
	dataLengthBuf := make([]byte, 4)

	n, err := io.ReadFull(p.conn, dataLengthBuf)

	if err != nil || n != 4 {
		log.Printf("[pivot] Error (read msg-length): %v\n", err)
		return nil, err
	}

	dataLength := int(binary.LittleEndian.Uint32(dataLengthBuf))
	if dataLength <= 0 {
		log.Printf("[pivot] read error: %s\n", err)
		return nil, errors.New("[pivot] zero data length")
	}

	dataBuf := make([]byte, dataLength)

	n, err = io.ReadFull(p.conn, dataBuf)

	if err != nil || n != dataLength {
		log.Printf("read error: %s\n", err)
		return nil, err
	}
	return dataBuf, err
}

func (p *NetConnPivotClient) lengthOf(message []byte) []byte {
	dataLengthBuf := new(bytes.Buffer)
	binary.Write(dataLengthBuf, binary.LittleEndian, uint32(len(message)))
	return dataLengthBuf.Bytes()
}

func (p *NetConnPivotClient) WriteEnvelope(envelope *pb.Envelope) error {
	plaintext, err := proto.Marshal(envelope)
	if err != nil {
		log.Printf("[pivot] Marshaling error: %s", err)
		return err
	}
	var peerPlaintext []byte

	if envelope.Type != pb.MsgPivotPeerPing && envelope.Type != pb.MsgPivotPeerEnvelope {
		ciphertext, err := p.serverCipherCtx.Encrypt(plaintext)
		if err != nil {
			log.Printf("[pivot] Server encryption error: %s", err)
			return err
		}
		peerData, err := proto.Marshal(&pb.PivotPeerEnvelope{
			Type: pb.MsgPivotSessionEnvelope,
			Peers: []*pb.PivotPeer{
				{PeerID: pivots.MyPeerID, Name: consts.PhantomName},
			},
			PivotSessionID: p.pivotSessionID,
			Data:           ciphertext,
		})
		if err != nil {
			log.Printf("[pivot] Marshaling peer error: %s", err)
			return err
		}
		peerPlaintext, _ = proto.Marshal(&pb.Envelope{
			Type: pb.MsgPivotPeerEnvelope,
			Data: peerData,
		})

	} else {
		peerPlaintext = plaintext
	}

	peerCiphertext, err := p.peerCipherCtx.Encrypt(peerPlaintext)
	if err != nil {
		log.Printf("[pivot] Peer encryption error: %s", err)
		return err
	}
	return p.write(peerCiphertext)
}

func (p *NetConnPivotClient) ReadEnvelope() (*pb.Envelope, error) {
	data, err := p.read()
	if err != nil {
		log.Printf("[pivot] Error reading message: %v", err)
		return nil, err
	}
	data, err = p.peerCipherCtx.DecryptWithoutSignatureCheck(data)
	if err != nil {
		log.Printf("[pivot] Peer decryption error: %s", err)
		return nil, err
	}
	incomingEnvelope := &pb.Envelope{}
	err = proto.Unmarshal(data, incomingEnvelope)
	if err != nil {
		log.Printf("[pivot] Error unmarshal origin envelope: %v", err)
		return nil, err
	}

	log.Printf("[pivot] Received incoming envelope: %+v", incomingEnvelope)

	if incomingEnvelope.Type == pb.MsgPivotPeerPing {
		return incomingEnvelope, nil
	}
	if incomingEnvelope.Type != pb.MsgPivotPeerEnvelope {
		return nil, errors.New("invalid message type")
	}
	peerEnvelope := &pb.PivotPeerEnvelope{}
	err = proto.Unmarshal(incomingEnvelope.Data, peerEnvelope)
	if err != nil {
		log.Printf("[pivot] Error unmarshal peer envelope: %v", err)
		return nil, err
	}
	if len(peerEnvelope.Peers) < 1 {
		log.Printf("[pivot] Empty peer list")
		return nil, errors.New("empty peer list")
	}

	if peerEnvelope.Peers[0].PeerID != pivots.MyPeerID {
		return incomingEnvelope, nil
	}

	plaintext, err := p.serverCipherCtx.Decrypt(peerEnvelope.Data)
	if err != nil {
		log.Printf("[pivot] Server decryption error: %s", err)
		return nil, err
	}
	envelope := &pb.Envelope{}
	err = proto.Unmarshal(plaintext, envelope)
	return envelope, err
}

func (p *NetConnPivotClient) CloseSession() error {
	return p.conn.Close()
}
