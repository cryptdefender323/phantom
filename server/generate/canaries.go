package generate


import (
	"fmt"
	"strings"

	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/server/db"
	"github.com/cryptdefender3232/phantom/server/db/models"
	"github.com/cryptdefender3232/phantom/util"
)

const (
	CanaryBucketName = "canaries"
	canaryPrefix     = "can://"
	canarySize       = 6
)

var (
	dnsCharSet = []rune("abcdefghijklmnopqrstuvwxyz0123456789-_")
)

func canarySubDomain() string {
	subdomain := []rune{}
	index := util.Intn(len(dnsCharSet) - 12)
	subdomain = append(subdomain, dnsCharSet[index])
	for i := 0; i < canarySize; i++ {
		index := util.Intn(len(dnsCharSet))
		subdomain = append(subdomain, dnsCharSet[index])
	}
	return string(subdomain)
}

func UpdateCanary(canary *clientpb.DNSCanary) error {
	dbSession := db.Session()
	result := dbSession.Save(&canary)
	return result.Error
}

type CanaryGenerator struct {
	ImplantName   string
	ParentDomains []string
}

func (g *CanaryGenerator) GenerateCanary() string {

	if len(g.ParentDomains) < 1 {
		buildLog.Warnf("No parent domains")
		return ""
	}

	index := util.Intn(len(g.ParentDomains))

	parentDomain := g.ParentDomains[index]
	parentDomain = strings.TrimPrefix(parentDomain, ".")
	if !strings.HasSuffix(parentDomain, ".") {
		parentDomain += "."
	}

	subdomain := canarySubDomain()
	canaryDomain := fmt.Sprintf("%s.%s", subdomain, parentDomain)
	buildLog.Infof("Generated new canary domain %s", canaryDomain)

	canary := &models.DNSCanary{
		ImplantName: g.ImplantName,
		Domain:      canaryDomain,
		Triggered:   false,
		Count:       0,
	}
	dbSession := db.Session()
	dbSession.Create(&canary)

	return canaryDomain
}
