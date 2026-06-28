package db


import (
	"fmt"
	"time"

	"github.com/cryptdefender3232/phantom/server/configs"
	"github.com/cryptdefender3232/phantom/server/db/models"
	"github.com/cryptdefender3232/phantom/server/log"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	clientLog = log.NamedLogger("db", "client")
)

func newDBClient() *gorm.DB {
	dbConfig := configs.GetDatabaseConfig()

	var dbClient *gorm.DB
	switch dbConfig.Dialect {
	case configs.Sqlite:
		dbClient = sqliteClient(dbConfig)
	case configs.Postgres:
		dbClient = postgresClient(dbConfig)
	case configs.MySQL:
		dbClient = mySQLClient(dbConfig)
	default:
		panic(fmt.Sprintf("Unknown DB Dialect: '%s'", dbConfig.Dialect))
	}

	var allDBModels []interface{} = append(make([]interface{}, 0),
		&models.AIConversation{},
		&models.AIConversationMessage{},
		&models.HttpC2Header{},
		&models.HttpC2ServerConfig{},
		&models.HttpC2ImplantConfig{},
		&models.HttpC2Config{},
		&models.HttpC2URLParameter{},
		&models.HttpC2PathSegment{},
		&models.Beacon{},
		&models.BeaconTask{},
		&models.DNSCanary{},
		&models.Crackstation{},
		&models.Benchmark{},
		&models.CrackJob{},
		&models.CrackTask{},
		&models.CrackCommand{},
		&models.CrackFile{},
		&models.CrackFileChunk{},
		&models.CertificateAuthority{},
		&models.Certificate{},
		&models.Host{},
		&models.KeyValue{},
		&models.WGKeys{},
		&models.MultiplayerWGKeys{},
		&models.WGPeer{},
		&models.WGIPReservation{},
		&models.ResourceID{},
		&models.HttpC2Cookie{},
		&models.IOC{},
		&models.ExtensionData{},
		&models.ImplantProfile{},
		&models.ImplantConfig{},
		&models.ImplantBuild{},
		&models.ImplantC2{},
		&models.EncoderAsset{},
		&models.KeyExHistory{},
		&models.CanaryDomain{},
		&models.Loot{},
		&models.Credential{},
		&models.Operator{},
		&models.Website{},
		&models.WebContent{},
		&models.ListenerJob{},
		&models.HTTPListener{},
		&models.DNSListener{},
		&models.WGListener{},
		&models.MultiplayerListener{},
		&models.MtlsListener{},
		&models.DnsDomain{},
		&models.MonitoringProvider{},
		&models.AuditLog{},
		&models.Engagement{},
		&models.EngagementSession{},
		&models.EngagementBeacon{},
		&models.Finding{},
	)

	var err error

	for _, model := range allDBModels {
		err = dbClient.AutoMigrate(model)
		if err != nil {
			clientLog.Error(err)
		}
	}

	sqlDB, err := dbClient.DB()
	if err != nil {
		clientLog.Error(err)
	}

	sqlDB.SetMaxIdleConns(dbConfig.MaxIdleConns)

	sqlDB.SetMaxOpenConns(dbConfig.MaxOpenConns)

	sqlDB.SetConnMaxLifetime(time.Hour)

	return dbClient
}

func postgresClient(dbConfig *configs.DatabaseConfig) *gorm.DB {
	dsn, err := dbConfig.DSN()
	if err != nil {
		panic(err)
	}
	dbClient, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		PrepareStmt: true,
		Logger:      getGormLogger(dbConfig),
	})
	if err != nil {
		panic(err)
	}
	return dbClient
}

func mySQLClient(dbConfig *configs.DatabaseConfig) *gorm.DB {
	dsn, err := dbConfig.DSN()
	if err != nil {
		panic(err)
	}
	dbClient, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		PrepareStmt: true,
		Logger:      getGormLogger(dbConfig),
	})
	if err != nil {
		panic(err)
	}
	return dbClient
}
