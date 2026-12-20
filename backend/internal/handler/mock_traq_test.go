package handler

import (
	"net/http"
	"testing"
	"testing/fstest"

	"github.com/labstack/echo/v5"
	"github.com/traP-jp/h26w_02/backend/internal/api"
)

func TestTraQExportMock(t *testing.T) {
	// Synthetic records only. The reply intentionally appears before its prompt.
	dir := fstest.MapFS{
		"gps-ogiri-traq-users.json": {Data: []byte(`{
            "channel_id":"10000000-0000-4000-8000-000000000000",
            "users":[{"user_id":"10000000-0000-4000-8000-000000000001","traq_id":"tester","display_name":"Test"}]
        }`)},
		"gps-ogiri-all-posts.json": {Data: []byte(`{
            "channel_id":"10000000-0000-4000-8000-000000000000",
            "messages":[
                {"id":"10000000-0000-4000-8000-000000000002","author_id":"10000000-0000-4000-8000-000000000001",
                 "created_at":"2026-01-02T00:00:00.123456Z","text":"回答\nhttps://q.trap.jp/messages/10000000-0000-4000-8000-000000000003",
                 "w_count":12,"w_stamp_count":4,"stamps":[{"count":4,"user_count":1},{"count":2}]},
                {"id":"10000000-0000-4000-8000-000000000003","author_id":"10000000-0000-4000-8000-000000000001",
                 "created_at":"2026-01-01T00:00:00Z","text":"お題「テスト」\nhttps://q.trap.jp/files/10000000-0000-4000-8000-000000000004"}
            ]
        }`)},
	}
	h, err := NewMockHandlerFromTraQ(dir)
	if err != nil {
		t.Fatal(err)
	}
	e := echo.New()
	api.RegisterHandlersWithBaseURL(e, h, "/api")
	users := mockGet[[]api.User](t, e, "/api/users?name=tester")
	if len(users) != 1 || users[0].DisplayName != "Test" {
		t.Fatal("expected one exported user")
	}
	p := mockGet[api.Prompt](t, e, "/api/prompts/current")
	if p.Id == p.Message.Id || p.Message.ImageUrl == nil || p.Message.Content != "お題「テスト」" {
		t.Fatal("unexpected prompt or attachment")
	}
	page := mockGet[api.JokePage](t, e, "/api/prompts/"+p.Id.String()+"/jokes")
	if len(page.Items) != 1 || page.NextCursor != nil {
		t.Fatal("expected the one linked reply")
	}
	j := page.Items[0]
	if j.Prompt.Id != p.Id || j.Message.Content != "回答" || j.Message.Author == nil || j.Message.Author.Id != users[0].Id ||
		j.WStampCount != 4 || j.TotalStampCount != 6 {
		t.Fatal("reply, author or stamp mismatch")
	}
	body, contentType := mockMultipart(t, map[string]string{"body": "new anonymous prompt"}, "")
	created := decodeMock[api.Prompt](t, mockRequest(t, e, http.MethodPost, "/api/prompts", contentType, body, http.StatusCreated))
	if latest := mockGet[api.Prompt](t, e, "/api/prompts/current"); latest.Id != created.Id {
		t.Fatal("new prompt did not become current")
	}
	for filter, want := range map[string]api.Prompt{"true": created, "false": p} {
		got := mockGet[api.PromptPage](t, e, "/api/search/prompts?anonymous="+filter)
		if len(got.Items) != 1 || got.Items[0].Id != want.Id {
			t.Errorf("wrong results for anonymous=%s", filter)
		}
	}
	delete(dir, "gps-ogiri-all-posts.json")
	if _, err := NewMockHandlerFromTraQ(dir); err == nil {
		t.Error("missing snapshot should fail instead of serving seeded records")
	}
}

func TestMatchReply(t *testing.T) {
	const first = "https://q.trap.jp/messages/10000000-0000-4000-8000-000000000001"
	const second = "https://q.trap.jp/messages/10000000-0000-4000-8000-000000000002"
	const unknown = "https://q.trap.jp/messages/10000000-0000-4000-8000-000000000003"
	prompts := map[string]api.Prompt{first: {}, second: {}}
	for _, text := range []string{"雑談", first, "回答 " + unknown, first + " 回答 " + second} {
		if _, _, ok := matchReply(text, prompts); ok {
			t.Errorf("unexpected match for %s", text)
		}
	}
	if _, body, ok := matchReply(first+"\n回答 "+unknown, prompts); !ok || body != "回答 "+unknown {
		t.Error("unrelated link was lost")
	}
}
