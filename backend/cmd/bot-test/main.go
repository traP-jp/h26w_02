package main

import (
	"context"
	"log"
	"os"

	"github.com/traPtitech/go-traq"
	traqwsbot "github.com/traPtitech/traq-ws-bot"
	"github.com/traPtitech/traq-ws-bot/payload"
)

func main() {
	token := os.Getenv("TRAQ_BOT_ACCESS_TOKEN")
	if token == "" {
		log.Fatal("TRAQ_BOT_ACCESS_TOKEN is required")
	}

	// 1. Bot を初期化（Origin 省略時はデフォルトで wss://q.trap.jp）
	bot, err := traqwsbot.NewBot(&traqwsbot.Options{
		AccessToken: token,
	})
	if err != nil {
		log.Fatal(err)
	}

	// 2. エラー時のハンドラ
	bot.OnError(func(message string) {
		log.Printf("ERROR: %s", message)
	})

	// 3. メッセージ受信時のハンドラ
	bot.OnMessageCreated(func(p *payload.MessageCreated) {
		log.Printf(
			"[received] channel=%s user=%s(bot=%v) text=%q",
			p.Message.ChannelID,
			p.Message.User.Name,
			p.Message.User.Bot,
			p.Message.PlainText,
		)

		// 【重要】Bot 自身の投稿を無視する（無限ループ防止！）
		if p.Message.User.Bot {
			return
		}

		// "!ping" と言われたら返信してみる
		if p.Message.PlainText == "!ping" {
			_, _, err := bot.API().
				MessageApi.
				PostMessage(context.Background(), p.Message.ChannelID).
				PostMessageRequest(traq.PostMessageRequest{
					Content: "pong!",
				}).
				Execute()
			if err != nil {
				log.Printf("post failed: %v", err)
			}
		}

		if p.Message.PlainText == "!quote" {
			content := "ボケのテスト\n\nhttps://q.trap.jp/messages/" + p.Message.ID
			_, _, err := bot.API().
				MessageApi.
				PostMessage(context.Background(), p.Message.ChannelID).
				PostMessageRequest(traq.PostMessageRequest{
					Content: content,
					Embed:   traq.PtrBool(true),
				}).
				Execute()
			if err != nil {
				log.Printf("quote post failed: %v", err)
			}
		}

		if p.Message.PlainText == "!image" {
			data, err := os.ReadFile("cmd/bot-test/test.jpeg")
			if err != nil {
				log.Printf("read failed: %v", err)
				return
			}

			fileID, err := uploadImage(context.Background(), token, p.Message.ChannelID, "test.jpeg", data)
			if err != nil {
				log.Printf("upload failed: %v", err)
				return
			}

			content := "お題「画像お題テスト」\n\nhttps://q.trap.jp/files/" + fileID
			_, _, err = bot.API().
				MessageApi.
				PostMessage(context.Background(), p.Message.ChannelID).
				PostMessageRequest(traq.PostMessageRequest{
					Content: content,
					Embed:   traq.PtrBool(true),
				}).
				Execute()
			if err != nil {
				log.Printf("image post failed: %v", err)
			}
		}

	})

	ctx := context.Background()

	// 1. チャンネル一覧から #gps/ogiri の UUID を探す
	chList, _, err := bot.API().ChannelApi.GetChannels(ctx).Execute()
	if err != nil {
		log.Fatal(err)
	}

	var gpsID, ogiriID string
	for _, ch := range chList.Public {
		if !ch.ParentId.IsSet() || ch.ParentId.Get() == nil {
			if ch.Name == "gps" {
				gpsID = ch.Id
			}
		}
	}
	for _, ch := range chList.Public {
		if ch.ParentId.Get() != nil && *ch.ParentId.Get() == gpsID && ch.Name == "ogiri" {
			ogiriID = ch.Id
		}
	}

	log.Printf("#gps/ogiri channelID = %s", ogiriID)

	// 2. スタンプ一覧から :w: の UUID を探す
	stamps, _, err := bot.API().StampApi.GetStamps(ctx).Execute()
	if err != nil {
		log.Fatal(err)
	}
	var wStampID string
	for _, s := range stamps {
		if s.Name == "w" {
			wStampID = s.Id
			break
		}
	}
	log.Printf(":w: stampID = %s", wStampID)

	//step2
	msgs, resp, err := bot.API().
		MessageApi.
		GetMessages(ctx, ogiriID).
		Limit(5).
		Order("desc").
		Execute()
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("X-TRAQ-MORE = %s", resp.Header.Get("X-TRAQ-MORE"))
	for _, m := range msgs {
		var wCount, totalCount int32
		for _, st := range m.Stamps {
			totalCount += st.Count
			if st.StampId == wStampID {
				wCount += st.Count
			}
		}
		log.Printf("id=%s w=%d total=%d content=%q", m.Id, wCount, totalCount, m.Content)
	}

	// 4. WebSocket 接続を開始（Ctrl+C で終了するまで待ち続ける）
	log.Println("Bot starting...")
	if err := bot.Start(); err != nil {
		log.Fatal(err)
	}
}

