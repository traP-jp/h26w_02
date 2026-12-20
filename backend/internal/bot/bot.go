package bot

import (
	"context"
	"errors"
	"log"

	"github.com/google/uuid"

	traqwsbot "github.com/traPtitech/traq-ws-bot"
	"github.com/traPtitech/traq-ws-bot/payload"
)

func New(ctx context.Context, token, channelID string) (*Bot, error) {

	bot, err := traqwsbot.NewBot(&traqwsbot.Options{
		AccessToken: token,
	})
	if err != nil {
		return nil, err
	}
	log.Printf("bot created")

	bot.OnError(func(message string) {
		log.Print("traQ BOT connection error")
	})

	if channelID == "" {
		channelList, _, err := bot.API().ChannelApi.GetChannels(ctx).Execute()
		if err != nil {
			return nil, err
		}

		var gpsID string
		for _, ch := range channelList.Public {
			if !ch.ParentId.IsSet() || ch.ParentId.Get() == nil {
				if ch.Name == "gps" {
					gpsID = ch.Id
					log.Printf("succeed to gps channelID ")
					break
				}
			}
		}
		for _, ch := range channelList.Public {
			if ch.ParentId.Get() != nil && *ch.ParentId.Get() == gpsID && ch.Name == "ogiri" {
				channelID = ch.Id
				log.Printf("succeed to ogiri channelID ")
				break
			}
		}

	}

	if id, err := uuid.Parse(channelID); err != nil || id == uuid.Nil {
		return nil, errors.New("no valid traQ channel configured or found")
	}
	me, _, err := bot.API().MeApi.GetMe(ctx).Execute()
	if err != nil {
		return nil, err
	}
	stamps, _, err := bot.API().StampApi.GetStamps(ctx).Execute()
	if err != nil {
		return nil, err
	}
	var wStampID string
	for _, s := range stamps {
		if s.Name == "w" {
			wStampID = s.Id
			break
		}
	}
	if id, err := uuid.Parse(wStampID); err != nil || id == uuid.Nil {
		return nil, errors.New("could not find :w: stamp")
	}

	instance := Bot{
		Ws: bot, UserID: me.Id,
		token:           token,
		originalChannel: channelID,
		wStampID:        wStampID,
	}

	return &instance, nil

}

func (b *Bot) OnError(fn func(message string)) {
	b.Ws.OnError(fn)
}

func (b *Bot) OnMessageCreated(fn func(*payload.MessageCreated)) {
	b.Ws.OnMessageCreated(fn)
}

func (b *Bot) Start() error {
	return b.Ws.Start()
}

func (b *Bot) ChannelID() string {
	return b.originalChannel
}

func (b *Bot) WStampID() string {
	return b.wStampID
}
