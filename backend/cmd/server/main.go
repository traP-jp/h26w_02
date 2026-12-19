package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/traP-jp/h26w_02/backend/internal/api"
	"github.com/traP-jp/h26w_02/backend/internal/database"
	"github.com/traP-jp/h26w_02/backend/internal/handler"
	"github.com/traP-jp/h26w_02/backend/internal/migration"
)

func main() {
	if os.Getenv("USE_MOCK") != "true" {
		prepareDatabase()
	}

	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(handler.MockParameterErrors)

	var origins []string
	for _, origin := range strings.Split(os.Getenv("CORS_ALLOW_ORIGINS"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			origins = append(origins, origin)
		}
	}
	if len(origins) == 0 {
		origins = []string{"*"}
	}
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: origins,
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))

	api.RegisterHandlersWithBaseURL(e, handler.NewMockHandler(), "/api")

	if err := e.Start(":8080"); err != nil {
		log.Fatal(err)
	}
}

func prepareDatabase() {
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

	if err := migration.Migrate(db); err != nil {
		log.Fatal(err)
	}
}
