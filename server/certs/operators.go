package certs


import (
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"

	"github.com/cryptdefender3232/phantom/server/db"
	"github.com/cryptdefender3232/phantom/server/db/models"
)

const (
	OperatorCA = "operator"

	clientNamespace = "client"
	serverNamespace = "server"
)

var (
	ErrOperatorClientCertificateNotFound = errors.New("operator client certificate not found in database")

	ErrInvalidOperatorClientCertificate = errors.New("invalid operator client certificate")
)

func OperatorClientGenerateCertificate(operator string) ([]byte, []byte, error) {
	cert, key := GenerateECCCertificate(OperatorCA, operator, false, true, true)
	err := saveCertificate(OperatorCA, ECCKey, fmt.Sprintf("%s.%s", clientNamespace, operator), cert, key)
	return cert, key, err
}

func OperatorClientGetCertificate(operator string) ([]byte, []byte, error) {
	return GetECCCertificate(OperatorCA, fmt.Sprintf("%s.%s", clientNamespace, operator))
}

func OperatorClientRemoveCertificate(operator string) error {
	return RemoveCertificate(OperatorCA, ECCKey, fmt.Sprintf("%s.%s", clientNamespace, operator))
}

func ValidateOperatorClientCertificate(peerCertificates []*x509.Certificate) error {
	if len(peerCertificates) == 0 || peerCertificates[0] == nil {
		return ErrInvalidOperatorClientCertificate
	}

	leaf := peerCertificates[0]
	if leaf.IsCA || leaf.Subject.CommonName == "" || !hasExtKeyUsage(leaf, x509.ExtKeyUsageClientAuth) {
		return ErrInvalidOperatorClientCertificate
	}

	pemBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: leaf.Raw,
	})
	if len(pemBytes) == 0 {
		return ErrInvalidOperatorClientCertificate
	}

	record := &models.Certificate{}
	result := db.Session().Select("id").Where(&models.Certificate{
		CommonName:     fmt.Sprintf("%s.%s", clientNamespace, leaf.Subject.CommonName),
		CAType:         OperatorCA,
		KeyType:        ECCKey,
		CertificatePEM: string(pemBytes),
	}).First(record)
	if result.Error == nil {
		return nil
	}
	if errors.Is(result.Error, db.ErrRecordNotFound) {
		return ErrOperatorClientCertificateNotFound
	}
	return result.Error
}

func hasExtKeyUsage(cert *x509.Certificate, usage x509.ExtKeyUsage) bool {
	for _, extKeyUsage := range cert.ExtKeyUsage {
		if extKeyUsage == usage {
			return true
		}
	}
	return false
}

func OperatorServerGetCertificate(hostname string) ([]byte, []byte, error) {
	return GetECCCertificate(OperatorCA, fmt.Sprintf("%s.%s", serverNamespace, hostname))
}

func OperatorServerGenerateCertificate(hostname string) ([]byte, []byte, error) {
	cert, key := GenerateECCCertificate(OperatorCA, hostname, false, false, true)
	err := saveCertificate(OperatorCA, ECCKey, fmt.Sprintf("%s.%s", serverNamespace, hostname), cert, key)
	return cert, key, err
}

func OperatorClientListCertificates() []*x509.Certificate {
	operatorCerts := []*models.Certificate{}
	dbSession := db.Session()
	result := dbSession.Where(&models.Certificate{CAType: OperatorCA}).Find(&operatorCerts)
	if result.Error != nil {
		certsLog.Error(result.Error)
		return []*x509.Certificate{}
	}

	certsLog.Infof("Found %d operator certs ...", len(operatorCerts))

	certs := []*x509.Certificate{}
	for _, operator := range operatorCerts {
		block, _ := pem.Decode([]byte(operator.CertificatePEM))
		if block == nil {
			certsLog.Warn("failed to parse certificate PEM")
			continue
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			certsLog.Warnf("failed to parse x.509 certificate %v", err)
			continue
		}
		certs = append(certs, cert)
	}
	return certs
}
