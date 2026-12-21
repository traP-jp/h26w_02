package bot

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/traPtitech/go-traq"
)

func TestFetchMyUserID(t *testing.T) {
	const token = "test-token"
	botID := uuid.NewString()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/users/me" {
			t.Errorf("request = %s %s, want GET /users/me", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+token {
			t.Errorf("Authorization = %q, want Bearer %s", got, token)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{
			"id": %q,
			"permissions": ["get_my_stamp_recommendations", "some_future_permission"],
			"futureField": {"enabled": true},
			"anotherField": 42
		}`, botID)
	}))
	t.Cleanup(server.Close)

	id, err := fetchMyUserID(t.Context(), nil, server.URL+"//", token)
	if err != nil {
		t.Fatal(err)
	}
	if id != botID {
		t.Errorf("fetchMyUserID() = %q, want %q", id, botID)
	}
}

func TestFetchMyUserIDErrors(t *testing.T) {
	validBody := fmt.Sprintf(`{"id":%q}`, uuid.NewString())
	tests := []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{"unauthorized", http.StatusUnauthorized, validBody, "HTTP 401"},
		{"server error", http.StatusInternalServerError, validBody, "HTTP 500"},
		{"invalid JSON", http.StatusOK, `{"id":`, "decode traQ /users/me response"},
		{"empty ID", http.StatusOK, `{"id":""}`, "invalid traQ /users/me ID"},
		{"invalid UUID", http.StatusOK, `{"id":"not-a-uuid"}`, "invalid traQ /users/me ID"},
		{"nil UUID", http.StatusOK, `{"id":"00000000-0000-0000-0000-000000000000"}`, "nil UUID"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				io.WriteString(w, tt.body)
			}))
			t.Cleanup(server.Close)

			id, err := fetchMyUserID(t.Context(), server.Client(), server.URL, "test-token")
			if id != "" || err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("fetchMyUserID() = (%q, %v), want empty ID and error containing %q", id, err, tt.wantErr)
			}
		})
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestNewWithUnknownPermissions(t *testing.T) {
	const token = "test-token"
	botID, channelID, stampID := uuid.NewString(), uuid.NewString(), uuid.NewString()
	stamps := []traq.StampWithThumbnail{{Id: stampID, Name: "w", CreatorId: botID, FileId: uuid.NewString()}}

	oldTransport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = oldTransport })
	http.DefaultTransport = roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Scheme != "https" || r.URL.Host != "q.trap.jp" {
			return nil, fmt.Errorf("unexpected traQ URL %s", r.URL)
		}
		if r.Header.Get("Authorization") != "Bearer "+token {
			return nil, fmt.Errorf("unexpected Authorization header for %s", r.URL.Path)
		}

		resp := httptest.NewRecorder()
		resp.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v3/users/me":
			fmt.Fprintf(resp, `{"id":%q,"permissions":["get_my_stamp_recommendations","future_unknown_permission"]}`, botID)
		case "GET /api/v3/stamps":
			if err := json.NewEncoder(resp).Encode(stamps); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("unexpected traQ request %s %s", r.Method, r.URL.Path)
		}
		return resp.Result(), nil
	})

	b, err := New(t.Context(), token, channelID)
	if err != nil {
		t.Fatal(err)
	}
	if b.UserID != botID {
		t.Errorf("UserID = %q, want %q", b.UserID, botID)
	}
	if got := b.ChannelID(); got != channelID {
		t.Errorf("ChannelID() = %q, want %q", got, channelID)
	}
	if got := b.WStampID(); got != stampID {
		t.Errorf("WStampID() = %q, want %q", got, stampID)
	}
}
