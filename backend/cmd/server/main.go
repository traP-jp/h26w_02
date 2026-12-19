package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/traPtitech/traq-ws-bot/payload"

	"github.com/traP-jp/h26w_02/backend/internal/api"
	"github.com/traP-jp/h26w_02/backend/internal/bot"
	"github.com/traP-jp/h26w_02/backend/internal/database"
	"github.com/traP-jp/h26w_02/backend/internal/handler"
	"github.com/traP-jp/h26w_02/backend/internal/repository"
)

func main() {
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

	if os.Getenv("USE_MOCK") == "true" {
		api.RegisterHandlersWithBaseURL(e, handler.NewMockHandler(), "/api")
	} else {
		db := database.PrepareDatabase()
		repo := repository.New(db)

		ctx := context.Background()
		token := os.Getenv("TRAQ_BOT_ACCESS_TOKEN")
		if token != "" {
			b, err := bot.New(
				ctx,
				os.Getenv("TRAQ_BOT_ACCESS_TOKEN"),
				os.Getenv("TRAQ_OGIRI_CHANNEL_ID"),
			)
			if err != nil {
				log.Fatal(err)
			}

			h := handler.New(
				repo,
				b,
			)
			//仮のmockハンドラ
			_ = h

			b.OnMessageCreated(func(p *payload.MessageCreated) {
				if !p.Message.User.Bot && p.Message.PlainText == "!ping" {
					b.ReplyPong()
				}
				log.Printf("[bot] channel=%s user=%s text=%q", p.Message.ChannelID, p.Message.User.Name, p.Message.PlainText)
			})
			go func() {
				if err := b.Start(); err != nil {
					log.Printf("bot stopped: %v", err)
				}
			}()
		} else {
			log.Print("Bot isnt awaked due to lack of token")
		}
		//仮のmockハンドラ
		api.RegisterHandlersWithBaseURL(e, handler.NewMockHandler(), "/api")
	}

	if err := e.Start(":8080"); err != nil {
		log.Fatal(err)
	}
}
