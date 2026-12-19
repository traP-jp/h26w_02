package bot

import (
	traqwsbot "github.com/traPtitech/traq-ws-bot"
)

type Bot struct {
	Ws              *traqwsbot.Bot
	token           string
	originalChannel string
	wStampID        string
}
