package bot

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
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

func stubTraQTransport(t *testing.T, transport roundTripperFunc) {
	t.Helper()
	oldTransport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = oldTransport })
	http.DefaultTransport = transport
}

func TestNewWithUnknownPermissions(t *testing.T) {
	const token = "test-token"
	botID, channelID, stampID := uuid.NewString(), uuid.NewString(), uuid.NewString()
	stamps := []traq.StampWithThumbnail{{Id: stampID, Name: "w", CreatorId: botID, FileId: uuid.NewString()}}

	stubTraQTransport(t, func(r *http.Request) (*http.Response, error) {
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

	b, err := New(t.Context(), token, channelID, "")
	if err != nil {
		t.Fatal(err)
	}
	if b.UserID != botID {
		t.Errorf("UserID = %q, want %q", b.UserID, botID)
	}
	if got := b.ChannelID(); got != channelID {
		t.Errorf("ChannelID() = %q, want %q", got, channelID)
	}
	if got := b.PostChannelID(); got != b.ChannelID() {
		t.Errorf("PostChannelID() = %q, want read channel %q", got, b.ChannelID())
	}
	if got := b.WStampID(); got != stampID {
		t.Errorf("WStampID() = %q, want %q", got, stampID)
	}
}

func TestSeparateReadAndPostChannels(t *testing.T) {
	readChannelID, postChannelID := uuid.NewString(), uuid.NewString()
	botID, stampID, fileID := uuid.NewString(), uuid.NewString(), uuid.NewString()
	readMessages := "GET /api/v3/channels/" + readChannelID + "/messages"
	postMessage := "POST /api/v3/channels/" + postChannelID + "/messages"
	var requests []string
	stubTraQTransport(t, func(r *http.Request) (*http.Response, error) {
		request := r.Method + " " + r.URL.Path
		requests = append(requests, request)
		status := http.StatusOK
		var body any
		switch request {
		case "GET /api/v3/users/me":
			body = map[string]string{"id": botID}
		case "GET /api/v3/stamps":
			body = []traq.StampWithThumbnail{{Id: stampID, Name: "w", CreatorId: botID, FileId: uuid.NewString()}}
		case readMessages:
			body = []traq.Message{}
		case "POST /api/v3/files":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				return nil, err
			}
			defer r.MultipartForm.RemoveAll()
			if got := r.FormValue("channelId"); got != postChannelID {
				t.Errorf("upload channelId = %q, want %q", got, postChannelID)
			}
			status = http.StatusCreated
			body = map[string]string{"id": fileID}
		case postMessage:
			status = http.StatusCreated
			body = traq.Message{Id: uuid.NewString(), UserId: botID, ChannelId: postChannelID}
		default:
			return nil, fmt.Errorf("unexpected traQ request %s", request)
		}
		resp := httptest.NewRecorder()
		resp.Header().Set("Content-Type", "application/json")
		resp.WriteHeader(status)
		if err := json.NewEncoder(resp).Encode(body); err != nil {
			return nil, err
		}
		return resp.Result(), nil
	})

	ctx := t.Context()
	b, err := New(ctx, "test-token", "\t"+readChannelID+" ", " "+postChannelID+"\n")
	if err != nil {
		t.Fatal(err)
	}
	if got := b.ChannelID(); got != readChannelID {
		t.Errorf("ChannelID() = %q, want %q", got, readChannelID)
	}
	if got := b.PostChannelID(); got != postChannelID {
		t.Errorf("PostChannelID() = %q, want %q", got, postChannelID)
	}
	if _, _, err := b.FetchMessages(ctx, 20, "desc", nil, nil); err != nil {
		t.Fatalf("FetchMessages: %v", err)
	}
	if _, _, err := b.MessagePage(ctx, 0); err != nil {
		t.Fatalf("MessagePage: %v", err)
	}
	prompt, err := b.PostPrompt(ctx, "test prompt", "test.png", []byte("\x89PNG\r\n\x1a\n"), "")
	if err != nil {
		t.Fatalf("PostPrompt: %v", err)
	}
	if _, err := b.PostJoke(ctx, prompt.Id, "test joke", ""); err != nil {
		t.Fatalf("PostJoke: %v", err)
	}
	wantRequests := []string{
		"GET /api/v3/users/me",
		"GET /api/v3/stamps",
		readMessages,
		readMessages,
		"POST /api/v3/files",
		postMessage,
		postMessage,
	}
	if !slices.Equal(requests, wantRequests) {
		t.Errorf("requests = %q, want %q", requests, wantRequests)
	}
}

func TestNewRejectsInvalidPostChannel(t *testing.T) {
	stubTraQTransport(t, func(r *http.Request) (*http.Response, error) {
		err := fmt.Errorf("unexpected traQ request %s %s", r.Method, r.URL.Path)
		t.Error(err)
		return nil, err
	})

	tests := []struct {
		name string
		id   string
	}{
		{"non-UUID", "not-a-uuid"},
		{"nil UUID", uuid.Nil.String()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := New(t.Context(), "test-token", uuid.NewString(), tt.id)
			if b != nil || err == nil || err.Error() != "no valid traQ post channel configured" {
				t.Errorf("New() = (%v, %v), want nil bot and a post channel error", b, err)
			}
		})
	}
}
