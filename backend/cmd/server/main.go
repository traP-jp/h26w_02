package main

import (
	"log"
	"net/http"
	"os"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/traP-jp/h26w_02/backend/internal/database"
	"github.com/traP-jp/h26w_02/backend/internal/migration"
)

func main() {
	// database の準備
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN is required")
	}

	db, err := database.Open(dsn)
	if err != nil {
		log.Fatal(err)
	}

	// migration
	if err := migration.Migrate(db); err != nil {
		log.Fatal(err)
	}

	// Echo の起動
	e := echo.New()

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	e.GET("/health", func(c *echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	if err := e.Start(":8080"); err != nil {
		log.Fatal(err)
	}
}
