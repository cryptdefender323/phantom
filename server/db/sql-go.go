//go:build go_sqlite

package db


import (
	"github.com/cryptdefender3232/phantom/server/configs"
	gosqlite "github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func sqliteClient(dbConfig *configs.DatabaseConfig) *gorm.DB {
	dsn, err := dbConfig.DSN()
	if err != nil {
		panic(err)
	}
	clientLog.Infof("sqlite -> %s", dsn)

	dbClient, err := gorm.Open(gosqlite.Open(dsn), &gorm.Config{
		PrepareStmt: true,
		Logger:      getGormLogger(dbConfig),
	})
	if err != nil {
		panic(err)
	}
	return dbClient
}
