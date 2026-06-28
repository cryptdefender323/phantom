package credentials


import (
	"strings"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
)

func SniffHashType(unknownHash string) clientpb.HashType {
	if strings.HasPrefix(unknownHash, "$DCC2$") {
		return clientpb.HashType_DCC2
	}
	if strings.HasPrefix(unknownHash, "$krb5pa$23$") {
		return clientpb.HashType_KERBEROS_23_SA_REQ_PREAUTH
	}
	if strings.HasPrefix(unknownHash, "$krb5tgs$23$") {
		return clientpb.HashType_KERBEROS_23_TGS_REP
	}
	if strings.HasPrefix(unknownHash, "$krb5asrep$23$") {
		return clientpb.HashType_KERBEROS_23_AS_REP
	}
	if strings.HasPrefix(unknownHash, "$krb5tgs$17$") {
		return clientpb.HashType_KERBEROS_17_TGS_REP
	}
	if strings.HasPrefix(unknownHash, "$krb5pa$17$") {
		return clientpb.HashType_KERBEROS_17_PREAUTH
	}
	if strings.HasPrefix(unknownHash, "$krb5tgs$18$") {
		return clientpb.HashType_KERBEROS_18_TGS_REP
	}
	if strings.HasPrefix(unknownHash, "$krb5pa$18$") {
		return clientpb.HashType_KERBEROS_18_PREAUTH
	}
	if strings.HasPrefix(unknownHash, "$2a$") {
		return clientpb.HashType_BCRYPT_UNIX
	}
	if strings.HasPrefix(unknownHash, "$6$") {
		return clientpb.HashType_SHA512_CRYPT_UNIX
	}
	if strings.HasPrefix(unknownHash, "SCRYPT:") {
		return clientpb.HashType_SCRYPT
	}
	return clientpb.HashType_INVALID
}
