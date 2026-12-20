package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/traP-jp/h26w_02/backend/internal/api"
	"github.com/traP-jp/h26w_02/backend/internal/bot"
	"github.com/traPtitech/go-traq"
)

func TestInlineStampImage(t *testing.T) {
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	stampID := uuid.NewString()
	lists, images := 0, 0
	media := "image/svg+xml"
	http.DefaultTransport = fakeTraQ(func(r *http.Request) *http.Response {
		if r.Method != "GET" || r.URL.Host != "q.trap.jp" || r.Header.Get("Authorization") != "Bearer test-bot" {
			t.Fatal("unexpected upstream request")
		}
		res := httptest.NewRecorder()
		res.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v3/users/me":
			fmt.Fprintf(res, `{"id":%q}`, uuid.NewString())
		case "/api/v3/stamps":
			lists++
			if err := json.NewEncoder(res).Encode([]traq.StampWithThumbnail{
				{Name: "w", Id: uuid.NewString(), CreatorId: uuid.NewString(), FileId: uuid.NewString()},
				{Name: "bo_qete-1", Id: stampID, CreatorId: uuid.NewString(), FileId: uuid.NewString()},
			}); err != nil {
				t.Fatal(err)
			}
		case "/api/v3/stamps/" + stampID + "/image":
			images++
			res.Header().Set("Content-Type", media)
			res.Header().Set("Set-Cookie", "untrusted=true")
			res.WriteString("<svg/>")
		default:
			t.Fatalf("unexpected upstream path %s", r.URL.Path)
		}
		return res.Result()
	})
	b, err := bot.New(t.Context(), "test-bot", uuid.NewString(), "")
	if err != nil {
		t.Fatal(err)
	}
	e := echo.New()
	api.RegisterHandlersWithBaseURL(e, New(nil, b), "/api")
	get := func(name string, status int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRecorder()
		e.ServeHTTP(r, httptest.NewRequest("GET", "/api/stamps/"+name+"/image", nil))
		if r.Code != status {
			t.Fatalf("status %d, want %d", r.Code, status)
		}
		return r
	}
	get("missing", 404)
	get(stampID, 404)
	r := get("bo_qete-1", 200)
	if r.Body.String() != "<svg/>" || r.Header().Get("Content-Type") != media || r.Header().Get("Content-Security-Policy") == "" || r.Header().Get("Set-Cookie") != "" {
		t.Fatal("invalid image response")
	}
	media = "text/html"
	get("bo_qete-1", 502)
	if lists != 1 || images != 2 {
		t.Fatalf("unexpected list/image counts %d/%d", lists, images)
	}
}
