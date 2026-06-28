
package minisign

import (
	"bytes"
	"crypto/ed25519"
	"encoding/binary"
	"hash"
	"io"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/blake2b"
)

const (
	EdDSA uint16 = 0x6445

	HashEdDSA uint16 = 0x4445

	RawSigSize = 2 + 8 + ed25519.SignatureSize
)

func GenerateKey(random io.Reader) (PublicKey, PrivateKey, error) {
	pub, priv, err := ed25519.GenerateKey(random)
	if err != nil {
		return PublicKey{}, PrivateKey{}, err
	}

	id := blake2b.Sum256(pub[:])
	publicKey := PublicKey{
		id: binary.LittleEndian.Uint64(id[:8]),
	}
	copy(publicKey.bytes[:], pub)

	privateKey := PrivateKey{
		RawID: publicKey.ID(),
	}
	copy(privateKey.RawBytes[:], priv)

	return publicKey, privateKey, nil
}

type Reader struct {
	message io.Reader
	hash    hash.Hash
}

func NewReader(r io.Reader) *Reader {
	h, err := blake2b.New512(nil)
	if err != nil {
		panic(err)
	}
	return &Reader{
		message: r,
		hash:    h,
	}
}

func (r *Reader) Read(p []byte) (int, error) {
	n, err := r.message.Read(p)
	r.hash.Write(p[:n])
	return n, err
}

func (r *Reader) Sign(privateKey PrivateKey) []byte {
	var (
		trustedComment = strconv.FormatInt(time.Now().Unix(), 10)
	)
	return r.SignWithComments(privateKey, trustedComment, "")
}

func (r *Reader) SignWithComments(privateKey PrivateKey, trustedComment, untrustedComment string) []byte {
	const isHashed = true
	return sign(privateKey, r.hash.Sum(nil), trustedComment, untrustedComment, isHashed)
}

func (r *Reader) Verify(publicKey PublicKey, signature []byte) bool {
	const isHashed = true
	return verify(publicKey, r.hash.Sum(nil), signature, isHashed)
}

func Sign(privateKey PrivateKey, message []byte) []byte {
	var (
		trustedComment = strconv.FormatInt(time.Now().Unix(), 10)
	)
	return SignWithComments(privateKey, message, trustedComment, "")
}

func SignRawBuf(privateKey PrivateKey, message []byte) [RawSigSize]byte {
	return signRaw(privateKey, message, false)
}

func VerifyRawBuf(publicKey PublicKey, rawMessage []byte) bool {
	return verifyRaw(publicKey, rawMessage, false)
}

func SignWithComments(privateKey PrivateKey, message []byte, trustedComment, untrustedComment string) []byte {
	const isHashed = false
	return sign(privateKey, message, trustedComment, untrustedComment, isHashed)
}

func Verify(publicKey PublicKey, message, signature []byte) bool {
	const isHashed = false
	return verify(publicKey, message, signature, isHashed)
}

func signRaw(privateKey PrivateKey, message []byte, isHashed bool) [RawSigSize]byte {
	var algorithm = EdDSA
	if isHashed {
		algorithm = HashEdDSA
	}
	var (
		msgSignature = ed25519.Sign(ed25519.PrivateKey(privateKey.RawBytes[:]), message)
	)
	var rawSig [RawSigSize]byte
	binary.LittleEndian.PutUint16(rawSig[:2], algorithm)
	binary.LittleEndian.PutUint64(rawSig[2:10], privateKey.ID())
	copy(rawSig[10:], msgSignature[:])
	return rawSig
}

func verifyRaw(publicKey PublicKey, rawMessage []byte, isHashed bool) bool {
	if len(rawMessage) < RawSigSize+1 {
		return false
	}
	rawSigBuf := rawMessage[:RawSigSize]
	algorithm := binary.LittleEndian.Uint16(rawSigBuf[:2])
	keyID := binary.LittleEndian.Uint64(rawSigBuf[2:10])
	signature := rawSigBuf[10:]
	message := rawMessage[RawSigSize:]

	if keyID != publicKey.ID() {
		return false
	}
	if algorithm == HashEdDSA && !isHashed {
		h := blake2b.Sum512(message)
		message = h[:]
	}
	if !ed25519.Verify(ed25519.PublicKey(publicKey.bytes[:]), message, signature[:]) {
		return false
	}
	return ed25519.Verify(ed25519.PublicKey(publicKey.bytes[:]), message, signature[:])
}

func sign(privateKey PrivateKey, message []byte, trustedComment, untrustedComment string, isHashed bool) []byte {
	var algorithm = EdDSA
	if isHashed {
		algorithm = HashEdDSA
	}

	var (
		msgSignature     = ed25519.Sign(ed25519.PrivateKey(privateKey.RawBytes[:]), message)
		commentSignature = ed25519.Sign(ed25519.PrivateKey(privateKey.RawBytes[:]), append(msgSignature, []byte(trustedComment)...))
	)
	signature := Signature{
		Algorithm: algorithm,
		KeyID:     privateKey.ID(),

		TrustedComment:   trustedComment,
		UntrustedComment: untrustedComment,
	}
	copy(signature.Signature[:], msgSignature)
	copy(signature.CommentSignature[:], commentSignature)

	text, err := signature.MarshalText()
	if err != nil {
		panic(err)
	}
	return text
}

func verify(publicKey PublicKey, message, signature []byte, isHashed bool) bool {
	var s Signature
	if err := s.UnmarshalText(signature); err != nil {
		return false
	}
	if s.KeyID != publicKey.ID() {
		return false
	}
	if s.Algorithm == HashEdDSA && !isHashed {
		h := blake2b.Sum512(message)
		message = h[:]
	}
	if !ed25519.Verify(ed25519.PublicKey(publicKey.bytes[:]), message, s.Signature[:]) {
		return false
	}
	globalMessage := append(s.Signature[:], []byte(s.TrustedComment)...)
	return ed25519.Verify(ed25519.PublicKey(publicKey.bytes[:]), globalMessage, s.CommentSignature[:])
}

func trimUntrustedComment(text []byte) []byte {
	s := bytes.SplitN(text, []byte{'\n'}, 2)
	if len(s) == 2 && strings.HasPrefix(string(s[0]), "untrusted comment: ") {
		return s[1]
	}
	return s[0]
}
