package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/traP-jp/h26w_02/backend/internal/api"
	"github.com/traP-jp/h26w_02/backend/internal/bot"
	"github.com/traP-jp/h26w_02/backend/internal/database"
	"github.com/traP-jp/h26w_02/backend/internal/handler"
	"github.com/traP-jp/h26w_02/backend/internal/repository"
	"github.com/traP-jp/h26w_02/backend/internal/stamps"
)

func main() {
	e := echo.New()
	e.Use(middleware.Recover())
	e.Use(handler.ParameterErrors)
	// Do not log raw URLs: the authorization callback contains a one-time code.
	var origins []string
	protection := http.NewCrossOriginProtection()
	for _, origin := range strings.Split(os.Getenv("CORS_ALLOW_ORIGINS"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			origins = append(origins, origin)
		}
	}
	if len(origins) == 0 && os.Getenv("TRAQ_BOT_ACCESS_TOKEN") == "" {
		origins = []string{"http://localhost:5173", "http://127.0.0.1:5173", "http://localhost:5174", "http://127.0.0.1:5174"}
	}
	for _, origin := range origins {
		if err := protection.AddTrustedOrigin(origin); err != nil {
			log.Fatal(err)
		}
	}
	if len(origins) > 0 {
		e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
			AllowOrigins: origins,
			AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodDelete, http.MethodOptions},
			AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
		}))
	}
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if err := protection.Check(c.Request()); err != nil {
				return c.JSON(403, api.Error{Code: "FORBIDDEN", Message: "Untrusted origin."})
			}
			ctx, cancel := context.WithTimeout(c.Request().Context(), 30*time.Second)
			defer cancel()
			c.SetRequest(c.Request().WithContext(ctx))
			return next(c)
		}
	})
	if os.Getenv("USE_MOCK") == "true" {
		api.RegisterHandlersWithBaseURL(e, handler.NewMockHandler(), "/api")
	} else {
		db := database.PrepareDatabase()
		var b *bot.Bot
		if token := os.Getenv("TRAQ_BOT_ACCESS_TOKEN"); token != "" {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			var err error
			b, err = bot.New(ctx, token, os.Getenv("TRAQ_OGIRI_CHANNEL_ID"), os.Getenv("TRAQ_TEST_CHANNEL_ID"))
			cancel()
			if err != nil {
				log.Fatalf("could not initialize traQ BOT: %v", err)
			}
		} else {
			log.Print("no traQ BOT configured: database reads only")
		}
		h := handler.New(repository.New(db), b)
		h.TrustShowcase = os.Getenv("TRUST_SHOWCASE_AUTH") == "true"
		id, secret := os.Getenv("TRAQ_STAMP_CLIENT_ID"), os.Getenv("TRAQ_STAMP_CLIENT_SECRET")
		if id != "" || secret != "" {
			if !h.TrustShowcase || b == nil {
				log.Fatal("stamp authorization requires trusted Showcase headers and a traQ BOT")
			}
			var err error
			h.Stamps, err = stamps.New(os.Getenv("BOQETE_ORIGIN"), id, secret)
			if err != nil {
				log.Fatal(err)
			}
		}
		api.RegisterHandlersWithBaseURL(e, h, "/api")
		if h.Channel != nil {
			go h.Channel.Run(context.Background())
		}
	}
	if dist := os.Getenv("UI_DIST"); dist != "" {
		if err := registerUI(e, dist); err != nil {
			log.Fatal(err)
		}
	}
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	if err := e.Start(addr); err != nil {
		log.Fatal(err)
	}
}
