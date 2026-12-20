package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"

	traqwsbot "github.com/traPtitech/traq-ws-bot"
	"github.com/traPtitech/traq-ws-bot/payload"
)

const traqAPIBaseURL = "https://q.trap.jp/api/v3"

func New(ctx context.Context, token, channelID, postChannelID string) (*Bot, error) {
	channelID = strings.TrimSpace(channelID)
	postChannelID = strings.TrimSpace(postChannelID)
	if postChannelID != "" {
		if id, err := uuid.Parse(postChannelID); err != nil || id == uuid.Nil {
			return nil, errors.New("no valid traQ post channel configured")
		}
	}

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
		channelList, _, err := bot.API().ChannelAPI.GetChannels(ctx).Execute()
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
	if postChannelID == "" {
		postChannelID = channelID
	}
	userID, err := fetchMyUserID(ctx, http.DefaultClient, traqAPIBaseURL, token)
	if err != nil {
		return nil, err
	}
	instance := Bot{
		Ws:              bot,
		UserID:          userID,
		token:           token,
		originalChannel: channelID,
		postChannel:     postChannelID,
	}
	w, err := instance.stampID(ctx, "w")
	if err != nil {
		return nil, fmt.Errorf("resolve :w: stamp: %w", err)
	}
	instance.wStampID = w.String()

	return &instance, nil

}

func fetchMyUserID(ctx context.Context, client *http.Client, baseURL, token string) (string, error) {
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(baseURL, "/")+"/users/me", nil)
	if err != nil {
		return "", fmt.Errorf("create traQ /users/me request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetch traQ /users/me: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("traQ /users/me returned HTTP %d", resp.StatusCode)
	}

	// Decode only the ID so new traQ permissions and fields do not break startup.
	var me struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&me); err != nil {
		return "", fmt.Errorf("decode traQ /users/me response: %w", err)
	}
	id, err := uuid.Parse(me.ID)
	if err != nil {
		return "", fmt.Errorf("invalid traQ /users/me ID: %w", err)
	}
	if id == uuid.Nil {
		return "", errors.New("traQ /users/me ID is a nil UUID")
	}
	return me.ID, nil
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

func (b *Bot) PostChannelID() string {
	return b.postChannel
}

func (b *Bot) WStampID() string {
	return b.wStampID
}
