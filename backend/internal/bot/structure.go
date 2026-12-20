package bot

import (
	traqwsbot "github.com/traPtitech/traq-ws-bot"
)

type Bot struct {
	UserID          string
	Ws              *traqwsbot.Bot
	token           string
	originalChannel string
	postChannel     string
	wStampID        string
	stamps          stampCatalog
}
