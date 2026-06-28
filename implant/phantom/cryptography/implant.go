package cryptography


import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"

	"log"
)

var (
	PeerAgePublicKey = "{{.Build.PeerPublicKey}}"
	peerAgePrivateKey = "{{.Build.PeerPrivateKey}}"
	PeerAgePublicKeySignature = `{{.Build.PeerPublicKeySignature}}`
	serverAgePublicKey = "{{.Build.AgeServerPublicKey}}"
	serverMinisignPublicKey = `{{.Build.MinisignServerPublicKey}}`

	ErrInvalidPeerKey = errors.New("invalid peer key")
)

func SetSecrets(peerPublicKey, peerPrivateKey, peerPublicKeySignature, serverPublicKey, minisignServerPublicKey string) {
	PeerAgePublicKey = peerPublicKey
	peerAgePrivateKey = peerPrivateKey
	PeerAgePublicKeySignature = peerPublicKeySignature
	serverAgePublicKey = serverPublicKey
	serverMinisignPublicKey = minisignServerPublicKey
}


func GetPeerAgeKeyPair() *AgeKeyPair {
	return &AgeKeyPair{
		Public:  PeerAgePublicKey,
		Private: peerAgePrivateKey,
	}
}

func GetServerAgePublicKey() string {
	return serverAgePublicKey
}

func MinisignVerify(message []byte, signature string) bool {
	serverPublicKey, err := DecodeMinisignPublicKey(serverMinisignPublicKey)
	if err != nil {
		log.Printf("failed to decode minisign public key: %s", err)
		return false
	}
	sig, err := DecodeMinisignSignature(signature)
	if err != nil {
		log.Printf("failed to decode minisign signature: %s", err)
		return false
	}
	valid, err := serverPublicKey.Verify(message, sig)
	if err != nil {
		log.Printf("minisign signature validation error: %s", err)
		return false
	}
	log.Printf("minisign signature validation: %v", valid)
	return valid
}

func AgeKeyExToServer(plaintext []byte) ([]byte, error) {
	recipientPublicKey := GetServerAgePublicKey()
	if recipientPublicKey == "" {
		panic("no server public key")
	}

	peerKeyPair := GetPeerAgeKeyPair()

	privateDigest := sha256.New()
	privateDigest.Write([]byte(peerKeyPair.Private))
	mac := hmac.New(sha256.New, privateDigest.Sum(nil))
	mac.Write(plaintext)

	ciphertext, err := AgeEncrypt(recipientPublicKey, append(mac.Sum(nil), plaintext...))
	if err != nil {
		return nil, err
	}

	publicDigest := sha256.Sum256([]byte(peerKeyPair.Public))
	msg := make([]byte, 32+len(ciphertext))
	copy(msg, publicDigest[:])
	copy(msg[32:], ciphertext)
	return msg, nil
}

func AgeEncryptToPeer(recipientPublicKey []byte, recipientPublicKeySig string, plaintext []byte) ([]byte, error) {
	valid := MinisignVerify(recipientPublicKey, recipientPublicKeySig)
	if !valid {
		return nil, ErrInvalidPeerKey
	}
	ciphertext, err := AgeEncrypt(string(recipientPublicKey), plaintext)
	if err != nil {
		return nil, err
	}
	return ciphertext, nil
}

func AgeDecryptFromPeer(senderPublicKey []byte, senderPublicKeySig string, ciphertext []byte) ([]byte, error) {
	valid := MinisignVerify(senderPublicKey, senderPublicKeySig)
	if !valid {
		return nil, ErrInvalidPeerKey
	}
	var peerPublicKey [32]byte
	copy(peerPublicKey[:], senderPublicKey)
	keyPair := GetPeerAgeKeyPair()
	plaintext, err := AgeDecrypt(keyPair.Private, ciphertext)
	if err != nil {
		return nil, err
	}
	return plaintext, nil
}
