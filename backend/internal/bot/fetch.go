package bot

import (
	"context"
	"time"

	"github.com/traPtitech/go-traq"
)

// 2つ目の戻り値: X-TRAQ-MORE
func (b *Bot) FetchMessages(
	ctx context.Context,
	limit int32,
	order string,
	since, until *time.Time,
) ([]traq.Message, bool, error) {
	req := b.Ws.API().
		MessageAPI.
		GetMessages(ctx, b.originalChannel).
		Limit(limit).
		Order(order)

	if since != nil {
		req = req.Since(*since)
	}
	if until != nil {
		req = req.Until(*until)
	}

	msgs, resp, err := req.Execute()
	if err != nil {
		return nil, false, err
	}
	hasMore := resp != nil && resp.Header.Get("X-TRAQ-MORE") == "true"
	return msgs, hasMore, nil
}

// 全ユーザー一覧を取得
func (b *Bot) FetchUsers(ctx context.Context) ([]traq.User, error) {
	users, _, err := b.Ws.API().
		UserAPI.
		GetUsers(ctx).
		IncludeSuspended(true).
		Execute()
	if err != nil {
		return nil, err
	}
	return users, nil
}

// traQ ID → UUID
func (b *Bot) FetchUserByName(ctx context.Context, name string) (*traq.User, error) {
	users, _, err := b.Ws.API().
		UserAPI.
		GetUsers(ctx).
		Name(name).
		Execute()
	if err != nil {
		return nil, err
	}
	if len(users) == 0 {
		return nil, nil
	}
	return &users[0], nil
}

// UUID → traQ ID
func (b *Bot) FetchUserByID(ctx context.Context, userID string) (*traq.UserDetail, error) {
	user, _, err := b.Ws.API().
		UserAPI.
		GetUser(ctx, userID).
		Execute()
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (b *Bot) FetchMessage(ctx context.Context, id string) (*traq.Message, error) {
	msg, _, err := b.Ws.API().MessageAPI.GetMessage(ctx, id).Execute()
	return msg, err
}

// MessagePage uses an offset to avoid dropping messages with equal timestamps.
func (b *Bot) MessagePage(ctx context.Context, offset int32) ([]traq.Message, bool, error) {
	msgs, resp, err := b.Ws.API().MessageAPI.GetMessages(ctx, b.originalChannel).Order("desc").Limit(100).Offset(offset).Execute()
	if err != nil {
		return nil, false, err
	}
	return msgs, resp.Header.Get("X-TRAQ-MORE") == "true", nil
}
