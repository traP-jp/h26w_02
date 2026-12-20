// Package service synchronizes the configured traQ channel with the application database.
package service

import (
	"context"
	"errors"
	"log"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/traP-jp/h26w_02/backend/internal/bot"
	"github.com/traP-jp/h26w_02/backend/internal/model"
	"github.com/traP-jp/h26w_02/backend/internal/repository"
	"github.com/traPtitech/go-traq"
	"github.com/traPtitech/traq-ws-bot/payload"
)

type Channel struct {
	repo         *repository.Repository
	bot          *bot.Bot
	mu           sync.Mutex
	users        map[string]uuid.UUID
	lastUserSync time.Time
	newest       string
}

func NewChannel(repo *repository.Repository, b *bot.Bot) *Channel {
	return &Channel{repo: repo, bot: b}
}

var (
	promptPrefix = regexp.MustCompile(`^お題[「『:：\s　]`)
	linkPattern  = regexp.MustCompile(`https://q\.trap\.jp/messages/([a-fA-F0-9-]{36})`)
	filePattern  = regexp.MustCompile(`https://q\.trap\.jp/files/([a-fA-F0-9-]{36})`)
	imagePattern = regexp.MustCompile(`(?i)https?://[^\s<>()]+\.(?:png|gif|jpe?g|webp)(?:\?[^\s<>()]*)?`)
)

func ImageURL(text string) *string {
	if file := filePattern.FindStringSubmatch(text); file != nil {
		return new("https://q.trap.jp/api/v3/files/" + file[1])
	}
	if image := imagePattern.FindString(text); image != "" {
		return &image
	}
	return nil
}

func (s *Channel) syncUsers(ctx context.Context) error {
	fetched, err := s.bot.FetchUsers(ctx)
	if err != nil {
		return err
	}
	users := make([]model.User, 0, len(fetched))
	ids := make(map[string]uuid.UUID, len(fetched))
	for _, user := range fetched {
		id, err := uuid.Parse(user.Id)
		if err != nil {
			return err
		}
		ids[user.Id] = id
		users = append(users, model.User{ID: id, Name: user.Name, DisplayName: user.DisplayName})
	}
	if err := s.repo.UpsertUsers(ctx, users); err != nil {
		return err
	}
	s.users = ids
	s.lastUserSync = time.Now()
	return nil
}

// Backfill on the first pass, then stop at the last successfully seen message.
// Import oldest pages first so references to older prompts resolve across pages.
func (s *Channel) Refresh(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.lastUserSync) > time.Hour {
		if err := s.syncUsers(ctx); err != nil {
			return err
		}
	}
	var pages [][]traq.Message
	var offset int32
	for {
		page, more, err := s.bot.MessagePage(ctx, offset)
		if err != nil {
			return err
		}
		if len(page) == 0 {
			break
		}
		if len(pages) > 0 && pages[len(pages)-1][0].Id == page[0].Id {
			return errors.New("traQ page did not advance")
		}
		pages = append(pages, page)
		for _, m := range page {
			if m.Id == s.newest {
				more = false
				break
			}
		}
		if !more {
			break
		}
		offset += int32(len(page))
	}
	for i := len(pages) - 1; i >= 0; i-- {
		if err := s.importPage(ctx, pages[i]); err != nil {
			return err
		}
	}
	if len(pages) > 0 {
		s.newest = pages[0][0].Id
	}
	return nil
}

func (s *Channel) counts(stamps []traq.MessageStamp) (w, total uint32) {
	for _, stamp := range stamps {
		if stamp.Count <= 0 {
			continue
		}
		total += uint32(stamp.Count)
		if stamp.StampId == s.bot.WStampID() {
			w += uint32(stamp.Count)
		}
	}
	return
}

func (s *Channel) importPage(ctx context.Context, page []traq.Message) error {
	var prompts []model.Prompt
	var messages []model.Message
	var ids []uuid.UUID
	type reply struct {
		msg    model.Message
		links  [][]string
		stamps []traq.MessageStamp
	}
	var replies []reply
	for _, m := range page {
		if m.ChannelId != s.bot.ChannelID() {
			continue
		}
		id, err := uuid.Parse(m.Id)
		if err != nil {
			return err
		}
		// Our own posts were stored with the authenticated author's ID or nil.
		// Never replace them with the BOT's identity or its formatted text.
		if m.UserId == s.bot.UserID {
			w, total := s.counts(m.Stamps)
			if err := s.repo.UpdateStampCounts(ctx, id, w, total); err != nil {
				return err
			}
			continue
		}
		content := strings.TrimSpace(m.Content)
		links := linkPattern.FindAllStringSubmatch(content, -1)
		isPrompt := promptPrefix.MatchString(content)
		if !isPrompt && len(links) == 0 {
			continue
		}
		author, known := s.users[m.UserId]
		if !known {
			user, err := s.bot.FetchUserByID(ctx, m.UserId)
			if err != nil {
				return err
			}
			author, err = uuid.Parse(user.Id)
			if err != nil {
				return err
			}
			if err := s.repo.UpsertUser(ctx, &model.User{ID: author, Name: user.Name, DisplayName: user.DisplayName}); err != nil {
				return err
			}
			s.users[m.UserId] = author
		}
		msg := model.Message{ID: id, Content: content, CreatedAt: m.CreatedAt.UTC(), AuthorID: &author, ImageURL: ImageURL(content)}
		if isPrompt {
			if file := filePattern.FindString(content); file != "" {
				msg.Content = strings.TrimSpace(strings.Replace(content, file, "", 1))
			}
			messages = append(messages, msg)
			prompts = append(prompts, model.Prompt{ID: uuid.New(), MessageID: id})
			continue
		}
		for _, link := range links {
			if ref, err := uuid.Parse(link[1]); err == nil {
				ids = append(ids, ref)
			}
		}
		replies = append(replies, reply{msg, links, m.Stamps})
	}
	if err := s.repo.ImportPosts(ctx, messages, prompts, nil); err != nil {
		return err
	}
	targets, err := s.repo.PromptIDs(ctx, ids)
	if err != nil {
		return err
	}
	messages = nil
	var jokes []model.Joke
	for _, r := range replies {
		var target uuid.UUID
		for _, link := range r.links {
			ref, err := uuid.Parse(link[1])
			if err != nil {
				continue
			}
			pid, found := targets[ref]
			if !found {
				continue
			}
			if target != uuid.Nil && target != pid {
				target = uuid.Nil
				break
			}
			target = pid
			r.msg.Content = strings.TrimSpace(strings.ReplaceAll(r.msg.Content, link[0], ""))
		}
		if target == uuid.Nil || r.msg.Content == "" {
			continue
		}
		w, total := s.counts(r.stamps)
		messages = append(messages, r.msg)
		jokes = append(jokes, model.Joke{ID: uuid.New(), MessageID: r.msg.ID, PromptID: &target, WStampCount: w, TotalStampCount: total})
	}
	return s.repo.ImportPosts(ctx, messages, nil, jokes)
}

func (s *Channel) RefreshCounts(ctx context.Context, id uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	msg, err := s.bot.FetchMessage(ctx, id.String())
	if err != nil {
		return err
	}
	if (msg.ChannelId != s.bot.ChannelID() && msg.ChannelId != s.bot.PostChannelID()) || msg.Id != id.String() {
		return errors.New("unexpected traQ message")
	}
	w, total := s.counts(msg.Stamps)
	return s.repo.UpdateStampCounts(ctx, id, w, total)
}

// The periodic refresh also catches missed events after reconnects.
func (s *Channel) Run(ctx context.Context) {
	wake := make(chan struct{}, 1)
	changed := func(channel string) {
		if channel == s.bot.ChannelID() {
			select {
			case wake <- struct{}{}:
			default:
			}
		}
	}
	s.bot.OnMessageCreated(func(p *payload.MessageCreated) { changed(p.Message.ChannelID) })
	s.bot.Ws.OnMessageUpdated(func(p *payload.MessageUpdated) {
		if p.Message.ChannelID != s.bot.ChannelID() {
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.users == nil {
			return
		}
		req, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		msg, err := s.bot.FetchMessage(req, p.Message.ID)
		if err != nil || s.importPage(req, []traq.Message{*msg}) != nil {
			log.Print("traQ edit sync failed")
		}
	})
	s.bot.Ws.OnMessageDeleted(func(p *payload.MessageDeleted) {
		if p.Message.ChannelID != s.bot.ChannelID() && p.Message.ChannelID != s.bot.PostChannelID() {
			return
		}
		id, err := uuid.Parse(p.Message.ID)
		if err != nil {
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if err := s.repo.DeleteMessage(ctx, id); err != nil {
			log.Print("traQ deletion sync failed")
		}
	})
	s.bot.Ws.OnBotMessageStampsUpdated(func(p *payload.BotMessageStampsUpdated) {
		id, err := uuid.Parse(p.MessageID)
		if err != nil {
			return
		}
		var w, total uint32
		for _, stamp := range p.Stamps {
			total += uint32(stamp.Count)
			if stamp.StampID == s.bot.WStampID() {
				w += uint32(stamp.Count)
			}
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if err := s.repo.UpdateStampCounts(ctx, id, w, total); err != nil {
			log.Print("traQ stamp sync failed")
		}
	})
	go func() {
		if err := s.bot.Start(); err != nil {
			log.Print("traQ websocket stopped")
		}
	}()
	timer := time.NewTicker(time.Minute)
	defer timer.Stop()
	for {
		req, cancel := context.WithTimeout(ctx, 3*time.Minute)
		if err := s.Refresh(req); err != nil {
			log.Printf("traQ sync failed (%T)", err)
		}
		cancel()
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		case <-wake:
		}
	}
}
