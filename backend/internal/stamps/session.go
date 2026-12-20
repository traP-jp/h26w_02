// Package stamps keeps the user's traQ grant on the server, separate from the BOT.
package stamps

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
)

const (
	issuer     = "https://q.trap.jp"
	apiURL     = issuer + "/api/v3"
	Callback   = "/api/stamps/callback"
	cookieName = "__Host-boqete-stamps"
)

type session struct {
	user                   uuid.UUID
	state, verifier, nonce string
	token                  string
	expires                time.Time
}

type Service struct {
	origin   string
	config   oauth2.Config
	client   *http.Client
	verify   func(context.Context, string) (*oidc.IDToken, error)
	mu       sync.Mutex
	sessions map[string]session
}

func New(origin, clientID, secret string) (*Service, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Host == "" || origin != "https://"+u.Host || clientID == "" || secret == "" {
		return nil, errors.New("set BOQETE_ORIGIN to the HTTPS origin without a path, TRAQ_STAMP_CLIENT_ID and TRAQ_STAMP_CLIENT_SECRET")
	}
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	keys := oidc.NewRemoteKeySet(oidc.ClientContext(context.Background(), client), apiURL+"/jwks")
	verifier := oidc.NewVerifier(issuer, keys, &oidc.Config{ClientID: clientID, SupportedSigningAlgs: []string{oidc.ES256}})
	return &Service{
		origin: origin, client: client, verify: verifier.Verify,
		config: oauth2.Config{
			ClientID: clientID, ClientSecret: secret, RedirectURL: origin + Callback,
			Scopes:   []string{"openid", "write"},
			Endpoint: oauth2.Endpoint{AuthURL: apiURL + "/oauth2/authorize", TokenURL: apiURL + "/oauth2/token", AuthStyle: oauth2.AuthStyleInParams},
		},
		sessions: make(map[string]session),
	}, nil
}

func (s *Service) SameOrigin(r *http.Request) bool {
	return r.Header.Get("Origin") == s.origin
}

func (s *Service) save(w http.ResponseWriter, entry session) {
	key := rand.Text()
	ttl := time.Until(entry.expires)
	s.mu.Lock()
	s.sessions[key] = entry
	s.mu.Unlock()
	time.AfterFunc(ttl, func() {
		s.mu.Lock()
		expired := s.sessions[key]
		delete(s.sessions, key)
		s.mu.Unlock()
		if expired.token != "" {
			_ = s.revoke(context.Background(), expired.token)
		}
	})
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: key, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, Path: "/", Expires: entry.expires})
}

func (s *Service) lookup(r *http.Request, user uuid.UUID, remove bool) session {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return session{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.sessions[c.Value]
	if !ok || entry.user != user || time.Now().After(entry.expires) {
		return session{}
	}
	if remove {
		delete(s.sessions, c.Value)
	}
	return entry
}

func (s *Service) Connected(r *http.Request, user uuid.UUID) bool {
	return s.lookup(r, user, false).token != ""
}

func (s *Service) Start(w http.ResponseWriter, user uuid.UUID) string {
	pending := session{user: user, state: rand.Text(), verifier: oauth2.GenerateVerifier(), nonce: rand.Text(), expires: time.Now().Add(5 * time.Minute)}
	s.save(w, pending)
	return s.config.AuthCodeURL(pending.state, oauth2.S256ChallengeOption(pending.verifier), oidc.Nonce(pending.nonce))
}

func (s *Service) Complete(w http.ResponseWriter, r *http.Request, user uuid.UUID) bool {
	q := r.URL.Query()
	pending := s.lookup(r, user, false)
	if pending.state == "" || pending.state != q.Get("state") {
		return false
	}
	if s.lookup(r, user, true).state == "" || q.Get("error") != "" || q.Get("code") == "" {
		return false
	}
	ctx := context.WithValue(r.Context(), oauth2.HTTPClient, s.client)
	token, err := s.config.Exchange(ctx, q.Get("code"), oauth2.VerifierOption(pending.verifier))
	if err != nil {
		return false
	}

	// traQ omits scope when all requested scopes were granted.
	scope := token.Extra("scope")
	granted, _ := scope.(string)
	raw, _ := token.Extra("id_token").(string)
	id, err := s.verify(ctx, raw)
	if err != nil || id.Subject != user.String() || id.Nonce != pending.nonce ||
		(scope != nil && !slices.Contains(strings.Fields(granted), "write")) || !token.Valid() {
		_ = s.revoke(ctx, token.AccessToken)
		return false
	}
	expires := time.Now().Add(time.Hour)
	if !token.Expiry.IsZero() && token.Expiry.Before(expires) {
		expires = token.Expiry
	}
	s.save(w, session{user: user, token: token.AccessToken, expires: expires})
	return true
}

func (s *Service) revoke(ctx context.Context, token string) error {
	body := url.Values{"token": {token}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL+"/oauth2/revoke", strings.NewReader(body.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New("traQ revocation failed")
	}
	return nil
}

func (s *Service) Disconnect(w http.ResponseWriter, r *http.Request, user uuid.UUID) error {
	entry := s.lookup(r, user, true)
	http.SetCookie(w, &http.Cookie{Name: cookieName, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, Path: "/", MaxAge: -1})
	if entry.token == "" {
		return nil
	}
	return s.revoke(r.Context(), entry.token)
}

// Add sends exactly one :w: using the visitor's token. The caller resolves both IDs server-side.
func (s *Service) Add(r *http.Request, user, message, stamp uuid.UUID) int {
	entry := s.lookup(r, user, false)
	if entry.token == "" {
		return http.StatusUnauthorized
	}
	endpoint := apiURL + "/messages/" + message.String() + "/stamps/" + stamp.String()
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, endpoint, strings.NewReader(`{"count":1}`))
	if err != nil {
		return http.StatusBadGateway
	}
	req.Header.Set("Authorization", "Bearer "+entry.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return http.StatusBadGateway
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusNoContent, http.StatusNotFound, http.StatusTooManyRequests:
		return resp.StatusCode
	case http.StatusUnauthorized, http.StatusForbidden:
		s.lookup(r, user, true)
		return resp.StatusCode
	default:
		return http.StatusBadGateway
	}
}
