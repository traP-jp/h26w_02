package handler

import (
	"github.com/traP-jp/h26w_02/backend/internal/bot"
	"github.com/traP-jp/h26w_02/backend/internal/repository"
)

type Handler struct {
	repo *repository.Repository
	bot  *bot.Bot
}

func New(repo *repository.Repository, bot *bot.Bot) *Handler {
	return &Handler{
		repo: repo,
		bot:  bot,
	}
}
