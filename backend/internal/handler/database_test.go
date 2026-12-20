package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/traP-jp/h26w_02/backend/internal/api"
	"github.com/traP-jp/h26w_02/backend/internal/bot"
	"github.com/traP-jp/h26w_02/backend/internal/database"
	"github.com/traP-jp/h26w_02/backend/internal/migration"
	"github.com/traP-jp/h26w_02/backend/internal/repository"
	"github.com/traP-jp/h26w_02/backend/internal/stamps"
	"github.com/traPtitech/go-traq"
)

type fakeTraQ func(r *http.Request) *http.Response

func (f fakeTraQ) RoundTrip(r *http.Request) (*http.Response, error) { return f(r), nil }

// Use a disposable MariaDB database. The HTTP client is intercepted before any network access.
func TestMariaDBAPI(t *testing.T) {
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("set TEST_DB_DSN to an empty MariaDB database")
	}
	db, err := database.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := migration.Migrate(db); err != nil {
		t.Fatal(err)
	}
	tx := db.Begin()
	defer tx.Rollback()
	repo := repository.New(tx)
	channel, botID, userID, stampID := uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString()
	promptID, jokeID := uuid.NewString(), uuid.NewString()
	user := traq.User{Id: userID, Name: "tester", DisplayName: "Test"}
	now := time.Now().UTC().Truncate(time.Microsecond)
	prompt := traq.Message{Id: promptID, UserId: userID, ChannelId: channel, Content: "お題「API test」", CreatedAt: now.Add(-time.Hour)}
	joke := traq.Message{Id: jokeID, UserId: userID, ChannelId: channel, Content: "API 100%\nhttps://q.trap.jp/messages/" + promptID, CreatedAt: now.Add(-time.Minute),
		Stamps: []traq.MessageStamp{{StampId: stampID, Count: 2}, {StampId: uuid.NewString(), Count: 7}}}
	var posted []traq.Message
	status := 201
	fileID := uuid.NewString()
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	http.DefaultTransport = fakeTraQ(func(r *http.Request) *http.Response {
		if r.URL.Host != "q.trap.jp" || r.Header.Get("Authorization") != "Bearer test-bot" {
			t.Fatal("unexpected traQ request")
		}
		resp := httptest.NewRecorder()
		resp.Header().Set("Content-Type", "application/json")
		var obj any
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v3/users/me":
			obj = traq.MyUserDetail{Id: botID}
		case "GET /api/v3/stamps":
			obj = []traq.StampWithThumbnail{{Id: stampID, Name: "w"}}
		case "GET /api/v3/users":
			obj = []traq.User{user}
		case "GET /api/v3/channels/" + channel + "/messages":
			if r.URL.Query().Get("offset") == "0" {
				resp.Header().Set("X-TRAQ-MORE", "true")
				obj = append(append([]traq.Message{}, posted...), joke)
			} else {
				obj = []traq.Message{prompt}
			}
		case "POST /api/v3/files":
			if r.FormValue("channelId") != channel {
				t.Error("wrong upload channel")
			}
			obj = map[string]string{"id": fileID}
			resp.WriteHeader(201)
		case "POST /api/v3/channels/" + channel + "/messages":
			var post traq.PostMessageRequest
			if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
				t.Fatal(err)
			}
			resp.WriteHeader(status)
			if status != 201 {
				break
			}
			m := traq.Message{Id: uuid.NewString(), UserId: botID, ChannelId: channel, Content: post.Content, CreatedAt: now}
			posted = append(posted, m)
			obj = m
		case "GET /api/v3/messages/" + jokeID:
			obj = joke
		default:
			t.Fatalf("unhandled upstream %s %s", r.Method, r.URL.Path)
		}
		if err := json.NewEncoder(resp).Encode(obj); err != nil {
			t.Fatal(err)
		}
		return resp.Result()
	})
	b, err := bot.New(t.Context(), "test-bot", channel, "")
	if err != nil {
		t.Fatal(err)
	}
	h := New(repo, b)
	e := echo.New()
	e.Use(ParameterErrors)
	api.RegisterHandlersWithBaseURL(e, h, "/api")
	get := func(path string, status int) { mockRequest(t, e, "GET", "/api/"+path, "", nil, status) }
	get("health", 200)
	get("me", 401)
	get("jokes?limit=101", 400)
	get("jokes?cursor=broken", 400)
	get("rankings?metric=unknown", 400)
	get("search/jokes?minWStampCount=-1", 400)
	get("search/jokes?sort=bad", 400)
	get("prompts/not-a-uuid", 400)
	get("prompts/"+uuid.NewString()+"/jokes", 404)
	for range 2 {
		if err := h.Channel.Refresh(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	current := mockGet[api.Prompt](t, e, "/api/prompts/current")
	if current.Message.Id.String() != promptID || current.Message.Author == nil || current.Message.Author.Name != "tester" {
		t.Fatal("channel import failed")
	}
	path := "/api/prompts/" + current.Id.String() + "/jokes"
	js := mockGet[api.JokePage](t, e, path)
	if len(js.Items) != 1 || js.Items[0].Message.Content != "API 100%" || js.Items[0].WStampCount != 2 || js.Items[0].TotalStampCount != 9 {
		t.Fatalf("wrong synced jokes: %+v", js)
	}
	if err := h.Channel.RefreshCounts(t.Context(), js.Items[0].Message.Id); err != nil {
		t.Fatal(err)
	}
	get("users/"+userID, 200)
	if users := mockGet[[]api.User](t, e, "/api/users?name=tester"); len(users) != 1 {
		t.Fatal("user lookup failed")
	}
	if items := mockGet[api.SearchPage](t, e, "/api/search?q=%25").Items; len(items) != 1 {
		t.Fatal("percent wildcard")
	}
	if items := mockGet[api.SearchPage](t, e, "/api/search?q=API").Items; len(items) != 2 {
		t.Fatal("mixed search")
	}
	mockRequest(t, e, "POST", path, "application/json", strings.NewReader(`{"body":"test","anonymous":false}`), 401)
	mockRequest(t, e, "POST", path, "application/json", strings.NewReader(`{"body":"  "}`), 400)
	login := func(method, path, body string, want int) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-Showcase-User", "tester")
		req.Header.Set("X-Forward-Auth-Type", "hard")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "https://app.example")
		out := httptest.NewRecorder()
		e.ServeHTTP(out, req)
		if out.Code != want {
			t.Fatalf("%s %s = %d, want %d", method, path, out.Code, want)
		}
		return out
	}
	login("GET", "/api/me", "", 401)
	h.TrustShowcase = true
	login("GET", "/api/me", "", 200)
	h.Stamps, err = stamps.New("https://app.example", "test", "test-secret")
	if err != nil {
		t.Fatal(err)
	}
	login("GET", "/api/stamps/session", "", 200)
	login("POST", "/api/stamps/connect", "", 200)
	login("GET", "/api/stamps/callback?error=denied", "", 303)
	login("DELETE", "/api/stamps/session", "", 204)
	login("POST", "/api/jokes/"+js.Items[0].Id.String()+"/w", "", 401)
	created := decodeMock[api.Joke](t, login("POST", path, `{"body":"named","anonymous":false}`, 201))
	if created.Message.Author == nil || len(posted) != 1 || !strings.Contains(posted[0].Content, promptID) || !strings.Contains(posted[0].Content, "by @tester") {
		t.Fatal("named reply attribution")
	}
	form, ct := mockMultipart(t, map[string]string{"body": "trial"}, "")
	anon := decodeMock[api.Prompt](t, mockRequest(t, e, "POST", "/api/prompts", ct, form, 201))
	if anon.Message.Author != nil || strings.Contains(posted[1].Content, "@tester") {
		t.Fatal("anonymous post attribution")
	}
	form, ct = mockMultipart(t, nil, "image.png")
	image := bytes.Replace(form.Bytes(), []byte("mock image contents"), []byte("\x89PNG\r\n\x1a\nfile"), 1)
	pic := decodeMock[api.Prompt](t, mockRequest(t, e, "POST", "/api/prompts", ct, bytes.NewReader(image), 201))
	if pic.Message.ImageUrl == nil || !strings.Contains(*pic.Message.ImageUrl, fileID) {
		t.Fatal("missing image")
	}
	get("prompts/current", 200)
	if items := mockGet[api.PromptPage](t, e, "/api/search/prompts?anonymous=true").Items; len(items) != 2 {
		t.Fatal("anonymous filter")
	}
	if items := mockGet[api.JokePage](t, e, "/api/search/jokes?minWStampCount=2&authorId="+userID).Items; len(items) != 1 {
		t.Fatal("joke filter")
	}
	for _, route := range []string{"prompts", "jokes", "rankings?metric=w", "rankings?metric=total", "search?q=API", "search/prompts", "search/jokes?sort=wStampCount"} {
		sep := "?"
		if strings.Contains(route, "?") {
			sep = "&"
		}
		ids := map[uuid.UUID]bool{}
		uri := "/api/" + route + sep + "limit=1"
		for i := 0; i < 4; i++ {
			page := mockGet[struct {
				Items []struct {
					Id     uuid.UUID
					Prompt api.Prompt
					Joke   api.Joke
				}
				NextCursor *string
			}](t, e, uri)
			if len(page.Items) != 1 {
				t.Fatal("empty page", route)
			}
			item := page.Items[0]
			id := item.Id
			if id == uuid.Nil {
				id = item.Joke.Id
				if id == uuid.Nil {
					id = item.Prompt.Id
				}
			}
			if id == uuid.Nil || ids[id] {
				t.Fatal("missing or duplicate ID", route)
			}
			ids[id] = true
			if page.NextCursor == nil {
				break
			}
			uri = "/api/" + route + sep + "limit=1&cursor=" + *page.NextCursor
		}
		want := 2
		if route == "prompts" || route == "search/prompts" {
			want = 3
		}
		if len(ids) != want {
			t.Fatalf("%s: got %d IDs, want %d", route, len(ids), want)
		}
	}
	for upstream, code := range map[int]string{403: "TRAQ_PUBLISH_FAILED", 503: "TRAQ_PUBLISH_UNCONFIRMED"} {
		status = upstream
		mockError(t, e, "POST", path, "application/json", strings.NewReader(`{"body":"failure"}`), 502, code, "")
	}
	if err := repo.DeleteMessage(t.Context(), current.Message.Id); err != nil {
		t.Fatal(err)
	}
	if len(mockGet[api.JokePage](t, e, "/api/jokes").Items) != 0 {
		t.Fatal("orphaned jokes were returned")
	}
}
