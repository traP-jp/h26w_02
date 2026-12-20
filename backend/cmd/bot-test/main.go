package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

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
				MessageAPI.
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
				MessageAPI.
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
				MessageAPI.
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
	chList, _, err := bot.API().ChannelAPI.GetChannels(ctx).Execute()

	//step2
	channelID, err := findChannelID(chList.Public, "event/hackathon/26winter/02/test")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("channelID = %s", channelID)

	// 4. WebSocket 接続を開始（Ctrl+C で終了するまで待ち続ける）
	log.Println("Bot starting...")
	if err := bot.Start(); err != nil {
		log.Fatal(err)
	}
}

func findChannelID(channels []traq.Channel, path string) (string, error) {
	parts := strings.Split(path, "/")

	parentID := "" // 最初は親なし（ルート直下）から探す
	for _, name := range parts {
		found := ""
		for _, ch := range channels {
			chParent := ""
			if ch.ParentId.Get() != nil {
				chParent = *ch.ParentId.Get()
			}
			if chParent == parentID && ch.Name == name {
				found = ch.Id
				break
			}
		}
		if found == "" {
			return "", fmt.Errorf("channel not found: %s (missing %q)", path, name)
		}
		parentID = found // 見つかった ID を次の階層の親にする
	}
	return parentID, nil
}
