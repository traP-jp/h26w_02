package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/traP-jp/h26w_02/backend/internal/database"
	"github.com/traP-jp/h26w_02/backend/internal/migration"
)

func main() {
	// Echo の起動
	e := echo.New()

	// database の準備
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

	db, err := database.Open(dsn)
	if err != nil {
		log.Fatal(err)
	}

	// migration
	if err := migration.Migrate(db); err != nil {
		log.Fatal(err)
	}

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	e.GET("/health", func(c *echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	if err := e.Start(":8080"); err != nil {
		log.Fatal(err)
	}
}
