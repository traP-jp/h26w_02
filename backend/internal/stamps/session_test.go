package stamps

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
)

type transport func(*http.Request) *http.Response

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r), nil
}

func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}
}

func TestStampAuthorization(t *testing.T) {
	for _, test := range []string{"success", "declined", "different account", "wrong nonce", "no write", "expired", "lost permission", "invalid state", "missing message"} {
		t.Run(test, func(t *testing.T) {
			s, err := New("https://app.example", "client", "test-secret")
			if err != nil {
				t.Fatal(err)
			}
			user, other := uuid.New(), uuid.New()
			message, stamp := uuid.New(), uuid.New()
			start := httptest.NewRecorder()
			u, err := url.Parse(s.Start(start, user))
			if err != nil {
				t.Fatal(err)
			}
			q := u.Query()
			if q.Get("scope") != "openid write" || q.Get("code_challenge_method") != "S256" || q.Get("nonce") == "" || q.Get("state") == "" || strings.Contains(u.String(), "test-secret") {
				t.Fatalf("unexpected authorization: %v", u)
			}
			cookie := start.Result().Cookies()[0]
			if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
				t.Fatal("unsafe cookie")
			}
			exchanges, writes, revokes := 0, 0, 0
			s.client.Transport = transport(func(r *http.Request) *http.Response {
				if r.URL.Host != "q.trap.jp" || r.Method != "POST" {
					t.Fatalf("unexpected request: %s", r.URL)
				}
				switch r.URL.Path {
				case "/api/v3/oauth2/token":
					exchanges++
					if oauth2.S256ChallengeFromVerifier(r.FormValue("code_verifier")) != q.Get("code_challenge") || r.FormValue("client_secret") != "test-secret" {
						t.Fatal("invalid token exchange")
					}
					token := map[string]any{"access_token": "test-user-token", "token_type": "Bearer", "expires_in": 600, "id_token": "identity"}
					if test == "no write" {
						token["scope"] = "openid"
					}
					if test == "expired" {
						token["expires_in"] = -10
					}
					body, _ := json.Marshal(token)
					return response(200, string(body))
				case "/api/v3/oauth2/revoke":
					revokes++
					if r.FormValue("token") != "test-user-token" {
						t.Fatal("unexpected token")
					}
					return response(200, "")
				case "/api/v3/messages/" + message.String() + "/stamps/" + stamp.String():
					writes++
					body, _ := io.ReadAll(r.Body)
					if r.Header.Get("Authorization") != "Bearer test-user-token" || string(body) != `{"count":1}` {
						t.Fatal("incorrect stamp")
					}
					if test == "lost permission" {
						return response(403, "")
					}
					if test == "missing message" && writes == 1 {
						return response(404, "")
					}
					return response(204, "")
				default:
					t.Fatalf("unexpected endpoint %s", r.URL)
					return nil
				}
			})
			s.verify = func(_ context.Context, raw string) (*oidc.IDToken, error) {
				if raw != "identity" {
					t.Fatal("missing ID token")
				}
				id := &oidc.IDToken{Subject: user.String(), Nonce: q.Get("nonce")}
				if test == "wrong nonce" {
					id.Nonce = "wrong"
				}
				if test == "different account" {
					id.Subject = other.String()
				}
				return id, nil
			}
			query := url.Values{"state": {q.Get("state")}, "code": {"test-code"}}
			if test == "declined" {
				query.Set("error", "access_denied")
			}
			if test == "invalid state" {
				query.Set("state", "wrong")
			}
			req := httptest.NewRequest("GET", Callback+"?"+query.Encode(), nil)
			req.AddCookie(cookie)
			callback := httptest.NewRecorder()
			if s.Complete(callback, req, other) {
				t.Fatal("wrong HARD user accepted")
			}
			ok := s.Complete(callback, req, user)
			if writes != 0 || s.Complete(callback, req, user) {
				t.Fatal("unexpected write or callback replay")
			}
			if test != "success" && test != "lost permission" && test != "missing message" {
				if ok || s.Connected(req, user) {
					t.Fatal("invalid grant accepted")
				}
				if (test == "declined" || test == "invalid state") && exchanges != 0 {
					t.Fatal("unexpected code exchange")
				}
				return
			}
			if !ok || exchanges != 1 {
				t.Fatal("authorization failed")
			}
			sessionCookie := callback.Result().Cookies()[0]
			if sessionCookie.Value == cookie.Value || strings.Contains(sessionCookie.Value, "test-user-token") {
				t.Fatal("session not rotated")
			}
			post := httptest.NewRequest("POST", "/api/jokes/test/w", nil)
			post.AddCookie(sessionCookie)
			if s.SameOrigin(post) || s.Add(post, other, message, stamp) != 401 || writes != 0 {
				t.Fatal("untrusted request or wrong user accepted")
			}
			post.Header.Set("Origin", "https://app.example")
			if !s.SameOrigin(post) || !s.Connected(post, user) {
				t.Fatal("grant unavailable")
			}
			status := s.Add(post, user, message, stamp)
			if writes != 1 {
				t.Fatal("expected one write")
			}
			if test == "lost permission" {
				if status != 403 || s.Connected(post, user) {
					t.Fatal("invalid session not cleared")
				}
				return
			}
			if test == "missing message" {
				if status != http.StatusNotFound || !s.Connected(post, user) {
					t.Fatal("missing message should not invalidate the grant")
				}
				status = s.Add(post, user, message, stamp)
				if writes != 2 {
					t.Fatal("expected a new request on retry")
				}
			}
			if status != 204 {
				t.Fatal(status)
			}
			if s.Disconnect(httptest.NewRecorder(), post, user) != nil || revokes != 1 || s.Connected(post, user) {
				t.Fatal("disconnect failed")
			}
		})
	}
}
