package c2


import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"

	implantCrypto "github.com/cryptdefender3232/phantom/implant/phantom/cryptography"
	"github.com/cryptdefender3232/phantom/server/certs"
	"github.com/cryptdefender3232/phantom/server/cryptography"
	"github.com/cryptdefender3232/phantom/server/db"
	"github.com/cryptdefender3232/phantom/server/db/models"
)

var (
	serverAgeKeyPair *cryptography.AgeKeyPair
)

func TestMain(m *testing.M) {
	implantBuild := setup()
	code1 := m.Run()
	cleanup(implantBuild)
	os.Exit(code1)
}

func setup() *models.ImplantBuild {
	var err error
	certs.SetupCAs()
	serverAgeKeyPair = cryptography.AgeServerKeyPair()
	peerAgeKeyPair, _ := cryptography.RandomAgeKeyPair()
	implantCrypto.SetSecrets(
		peerAgeKeyPair.Public,
		peerAgeKeyPair.Private,
		"",
		serverAgeKeyPair.Public,
		cryptography.MinisignServerPublicKey(),
	)

	digest := sha256.New()
	digest.Write([]byte(peerAgeKeyPair.Public))
	publicKeyDigest := hex.EncodeToString(digest.Sum(nil))

	implantBuild := &models.ImplantBuild{
		Name:                "test-" + publicKeyDigest,
		PeerPublicKey:       peerAgeKeyPair.Public,
		PeerPublicKeyDigest: publicKeyDigest,
		PeerPrivateKey:      peerAgeKeyPair.Private,

		AgeServerPublicKey: serverAgeKeyPair.Public,
	}
	err = db.Session().Create(implantBuild).Error
	if err != nil {
		panic(err)
	}
	return implantBuild
}

func cleanup(implantBuild *models.ImplantBuild) {
	if implantBuild != nil {
		db.Session().Delete(implantBuild)
	}
}
