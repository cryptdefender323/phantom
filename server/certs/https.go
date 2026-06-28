package certs


import (
	"crypto/rand"
	"crypto/rsa"
)

const (
	HTTPSCA = "https"
)

func HTTPSGenerateRSACertificate(host string) ([]byte, []byte, error) {

	certsLog.Debugf("Generating TLS certificate (RSA) for '%s' ...", host)

	var privateKey interface{}
	var err error

	privateKey, err = rsa.GenerateKey(rand.Reader, rsaKeySize())
	if err != nil {
		certsLog.Fatalf("Failed to generate private key %s", err)
		return nil, nil, err
	}
	subject := randomSubject(host)
	cert, key := generateCertificate(HTTPSCA, (*subject), false, false, privateKey)
	err = saveCertificate(HTTPSCA, RSAKey, host, cert, key)
	return cert, key, err
}
