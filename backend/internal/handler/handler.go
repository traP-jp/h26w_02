package handler

import (
	"github.com/traP-jp/h26w_02/backend/internal/api"
	"github.com/traP-jp/h26w_02/backend/internal/bot"
	"github.com/traP-jp/h26w_02/backend/internal/repository"
	"github.com/traP-jp/h26w_02/backend/internal/service"
	"github.com/traP-jp/h26w_02/backend/internal/stamps"
)

var _ api.ServerInterface = (*Handler)(nil)

type Handler struct {
	repo          *repository.Repository
	bot           *bot.Bot
	Channel       *service.Channel
	TrustShowcase bool
	Stamps        *stamps.Service
}

func New(repo *repository.Repository, b *bot.Bot) *Handler {
	h := &Handler{repo: repo, bot: b}
	if b != nil {
		h.Channel = service.NewChannel(repo, b)
	}
	return h
}
