package bot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"

	"github.com/google/uuid"

	"github.com/traPtitech/go-traq"
)

var ErrUnconfirmed = errors.New("traQ publication could not be confirmed")

func (b *Bot) uploadImage(ctx context.Context, filename string, data []byte) (string, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)

	// 1. channelId フィールド
	if err := w.WriteField("channelId", b.originalChannel); err != nil {
		return "", err
	}

	// 2. 正しい Content-Type（image/jpeg, image/png 等）を自動判定してパート作成
	mimeType := http.DetectContentType(data)
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{"name": "file", "filename": filename}))
	h.Set("Content-Type", mimeType)

	part, err := w.CreatePart(h)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(data); err != nil {
		return "", err
	}
	if err := w.Close(); err != nil {
		return "", err
	}

	// 3. traQ の POST /api/v3/files へ送信
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://q.trap.jp/api/v3/files", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+b.token)
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("traQ upload failed: status=%d", resp.StatusCode)
	}

	var result struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if _, err := uuid.Parse(result.ID); err != nil {
		return "", err
	}
	return result.ID, nil
}

func (b *Bot) PostPrompt(
	ctx context.Context,
	body,
	imageName string,
	imageData []byte,
	authorName string,
) (*traq.Message, error) {
	var parts []string

	if trimmed := strings.TrimSpace(body); trimmed != "" {
		parts = append(parts, fmt.Sprintf("お題「%s」", trimmed))
	}
	if authorName != "" {
		parts = append(parts, "\nby @"+authorName)
	}
	if len(imageData) > 0 {
		fileID, err := b.uploadImage(ctx, imageName, imageData)
		if err != nil {
			return nil, err
		}
		parts = append(parts, "https://q.trap.jp/files/"+fileID)
	}

	content := strings.Join(parts, "\n\n")
	return b.publish(ctx, content)
}

func (b *Bot) PostJoke(
	ctx context.Context,
	promptMessageID,
	body,
	authorName string,
) (*traq.Message, error) {
	parts := []string{strings.TrimSpace(body)}

	if authorName != "" {
		parts = append(parts, "\nby @"+authorName)
	}
	parts = append(parts, "https://q.trap.jp/messages/"+promptMessageID)

	content := strings.Join(parts, "\n\n")
	return b.publish(ctx, content)
}

func (b *Bot) publish(ctx context.Context, content string) (*traq.Message, error) {
	msg, resp, err := b.Ws.API().MessageAPI.PostMessage(ctx, b.originalChannel).
		PostMessageRequest(traq.PostMessageRequest{Content: content, Embed: traq.PtrBool(true)}).Execute()
	if err != nil {
		if resp == nil || resp.StatusCode < 400 || resp.StatusCode >= 500 || resp.StatusCode == 408 {
			return nil, ErrUnconfirmed
		}
		return nil, err
	}
	return msg, nil
}
