package handler

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/traP-jp/h26w_02/backend/internal/api"
)

type exportedUser struct {
	ID          uuid.UUID `json:"user_id"`
	Name        string    `json:"traq_id"`
	DisplayName string    `json:"display_name"`
}

type exportedMessage struct {
	ID          uuid.UUID `json:"id"`
	AuthorID    uuid.UUID `json:"author_id"`
	CreatedAt   time.Time `json:"created_at"`
	Text        string    `json:"text"`
	WStampCount int       `json:"w_stamp_count"`
	Stamps      []struct {
		Count int `json:"count"`
	} `json:"stamps"`
}

var (
	promptPrefix = regexp.MustCompile(`^お題[「『:：\s　]`)
	messageLink  = regexp.MustCompile(`https://q\.trap\.jp/messages/[0-9a-fA-F-]{36}`)
	fileLine     = regexp.MustCompile(`(?m)^https://q\.trap\.jp/files/([0-9a-fA-F-]{36})\r?$`)
)

func readExport(dir fs.FS, name string, dst any) error {
	data, err := fs.ReadFile(dir, name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, dst); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// NewMockHandlerFromTraQ loads a local snapshot once. Writes stay in memory.
func NewMockHandlerFromTraQ(dir fs.FS) (*MockHandler, error) {
	var users struct {
		ChannelID uuid.UUID      `json:"channel_id"`
		Users     []exportedUser `json:"users"`
	}
	var posts struct {
		ChannelID uuid.UUID         `json:"channel_id"`
		Messages  []exportedMessage `json:"messages"`
	}
	if err := readExport(dir, "gps-ogiri-traq-users.json", &users); err != nil {
		return nil, err
	}
	if err := readExport(dir, "gps-ogiri-all-posts.json", &posts); err != nil {
		return nil, err
	}
	if users.Users == nil || posts.Messages == nil || users.ChannelID == uuid.Nil || users.ChannelID != posts.ChannelID {
		return nil, fmt.Errorf("expected users and messages from the same traQ channel")
	}

	h := &MockHandler{users: make([]api.User, 0, len(users.Users))}
	authors := make(map[uuid.UUID]*mockAuthor)
	for i, u := range users.Users {
		if u.ID == uuid.Nil || authors[u.ID] != nil || u.Name == "" {
			return nil, fmt.Errorf("invalid or duplicate user at index %d", i)
		}
		author := &mockAuthor{Id: u.ID, Name: u.Name, DisplayName: u.DisplayName}
		authors[u.ID] = author
		h.users = append(h.users, api.User(*author))
	}

	// Index prompts first so replies can precede the referenced post in the export.
	prompts := make(map[string]api.Prompt)
	seen := make(map[uuid.UUID]bool)
	for i, m := range posts.Messages {
		if m.ID == uuid.Nil || seen[m.ID] || m.CreatedAt.IsZero() || authors[m.AuthorID] == nil {
			return nil, fmt.Errorf("invalid message, duplicate ID or unknown author at index %d", i)
		}
		seen[m.ID] = true
		content := strings.TrimSpace(m.Text)
		if !promptPrefix.MatchString(content) {
			continue
		}
		msg := m.message(content, authors[m.AuthorID])
		// The export has no MIME types. Treat a standalone attachment as an image in the mock.
		if file := fileLine.FindStringSubmatch(content); file != nil {
			msg.ImageUrl = new("https://q.trap.jp/api/v3/files/" + file[1])
			msg.Content = strings.TrimSpace(strings.Replace(content, file[0], "", 1))
		}
		prompt := api.Prompt{Id: m.mockID(), Message: msg}
		prompts["https://q.trap.jp/messages/"+m.ID.String()] = prompt
		h.prompts = append(h.prompts, prompt)
	}
	for _, m := range posts.Messages {
		if promptPrefix.MatchString(strings.TrimSpace(m.Text)) {
			continue
		}
		prompt, content, ok := matchReply(m.Text, prompts)
		if !ok {
			continue
		}
		total := 0
		for _, stamp := range m.Stamps {
			total += stamp.Count
		}
		h.jokes = append(h.jokes, api.Joke{
			Id: m.mockID(), Prompt: prompt, Message: m.message(content, authors[m.AuthorID]),
			WStampCount: m.WStampCount, TotalStampCount: total,
		})
	}
	return h, nil
}

// Keep boQete IDs stable across restarts and distinct from traQ message IDs.
func (m exportedMessage) mockID() uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("https://q.trap.jp/messages/"+m.ID.String()))
}

func (m exportedMessage) message(content string, author *mockAuthor) api.Message {
	return api.Message{Id: m.ID, CreatedAt: m.CreatedAt, Content: content, Author: author}
}

// Ignore unresolvable and ambiguous replies. Keep links unrelated to the prompt.
func matchReply(text string, prompts map[string]api.Prompt) (api.Prompt, string, bool) {
	var target string
	for _, link := range messageLink.FindAllString(text, -1) {
		if _, ok := prompts[link]; !ok {
			continue
		}
		if target != "" && target != link {
			return api.Prompt{}, "", false
		}
		target = link
	}
	if target == "" {
		return api.Prompt{}, "", false
	}
	content := strings.TrimSpace(strings.ReplaceAll(text, target, ""))
	return prompts[target], content, content != ""
}
