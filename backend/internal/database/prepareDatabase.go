package database

import (
	"fmt"
	"log"
	"os"

	"github.com/traP-jp/h26w_02/backend/internal/migration"
	"gorm.io/gorm"
)

func PrepareDatabase() *gorm.DB {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		user := os.Getenv("NS_MARIADB_USER")
		password := os.Getenv("NS_MARIADB_PASSWORD")
		host := os.Getenv("NS_MARIADB_HOSTNAME")
		port := os.Getenv("NS_MARIADB_PORT")
		dbName := os.Getenv("NS_MARIADB_DATABASE")

		if user == "" || host == "" || port == "" || dbName == "" {
			log.Fatal("DB_DSN or NS_MARIADB_* environment variables are required")
		}

		dsn = fmt.Sprintf(
			"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Asia%%2FTokyo",
			user,
			password,
			host,
			port,
			dbName,
		)
	}

	db, err := Open(dsn)
	if err != nil {
		log.Fatal(err)
	}

	if err := migration.Migrate(db); err != nil {
		log.Fatal(err)
	}

	return db
}
