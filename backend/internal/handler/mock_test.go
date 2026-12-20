package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/traP-jp/h26w_02/backend/internal/api"
)

const (
	unknownPromptID = "ffffffff-ffff-4fff-8fff-ffffffffffff"
	karaokePromptID = "b0000001-0000-4000-8000-000000000001"
	soraAuthorID    = "b0000000-0000-4000-8000-000000000001"
)

func TestMockHealth(t *testing.T) {
	e := newMockEcho()
	w := mockRequest(t, e, http.MethodGet, "/api/health", "", nil, http.StatusOK)
	if got := strings.TrimSpace(w.Body.String()); got != `{"status":"ok"}` {
		t.Fatalf("health body = %s", got)
	}
}

func TestMockListUsers(t *testing.T) {
	e := newMockEcho()
	const path = "/api/users"
	sora := api.User{Id: uuid.MustParse(soraAuthorID), Name: "sora", DisplayName: "そら"}
	seeded := []api.User{
		sora,
		{Id: uuid.MustParse("b0000000-0000-4000-8000-000000000002"), Name: "ren", DisplayName: "れん"},
		{Id: uuid.MustParse("b0000000-0000-4000-8000-000000000003"), Name: "mock_user", DisplayName: "Mock User"},
	}
	for _, tc := range []struct {
		name  string
		query string
		want  []api.User
	}{
		{name: "all users", want: seeded},
		{name: "exact match", query: "?name=sora", want: []api.User{sora}},
		{name: "no match", query: "?name=nobody", want: []api.User{}},
		{name: "case sensitive", query: "?name=Sora", want: []api.User{}},
		{name: "valid webhook name", query: "?name=" + url.QueryEscape("Webhook#abcdefghijklmnopqrstuv"), want: []api.User{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := mockGet[[]api.User](t, e, path+tc.query)
			if got == nil || !slices.Equal(got, tc.want) {
				t.Fatalf("users = %#v, want %#v", got, tc.want)
			}
		})
	}
	for _, name := range []string{"", "so.ra", strings.Repeat("a", 33), "Webhook#short"} {
		mockError(t, e, http.MethodGet, path+"?name="+url.QueryEscape(name), "", nil, http.StatusBadRequest, "INVALID_QUERY", "name")
	}
}

func TestMockGetUser(t *testing.T) {
	e := newMockEcho()
	const path = "/api/users/"
	want := api.User{Id: uuid.MustParse(soraAuthorID), Name: "sora", DisplayName: "そら"}
	if got := mockGet[api.User](t, e, path+soraAuthorID); got != want {
		t.Fatalf("user = %+v, want %+v", got, want)
	}

	const unknownUserID = "ffffffff-ffff-4fff-8fff-ffffffffffff"
	w := mockRequest(t, e, http.MethodGet, path+unknownUserID, "", nil, http.StatusNotFound)
	wantErr := api.Error{Code: "USER_NOT_FOUND", Message: "User was not found."}
	if got := decodeMock[api.Error](t, w); got != wantErr {
		t.Fatalf("error = %+v, want %+v", got, wantErr)
	}
	mockError(t, e, http.MethodGet, path+"not-a-uuid", "", nil, http.StatusBadRequest, "INVALID_QUERY", "userId")
}

func TestMockListAndGetPrompts(t *testing.T) {
	e := newMockEcho()
	const path = "/api/prompts"
	first := mockGet[api.PromptPage](t, e, path+"?limit=2")
	if len(first.Items) != 2 || first.NextCursor == nil || *first.NextCursor != "2" {
		t.Fatalf("unexpected first page: %+v", first)
	}
	second := mockGet[api.PromptPage](t, e, path+"?limit=2&cursor="+*first.NextCursor)
	if len(second.Items) != 2 || second.NextCursor != nil || !first.Items[1].Message.CreatedAt.After(second.Items[0].Message.CreatedAt) {
		t.Fatalf("unexpected second page: %+v", second)
	}
	from := first.Items[1].Message.CreatedAt.Format(time.RFC3339)
	filtered := mockGet[api.PromptPage](t, e, path+"?from="+url.QueryEscape(from))
	if len(filtered.Items) != 2 || filtered.Items[1].Id != first.Items[1].Id {
		t.Fatalf("inclusive from filter returned %+v", filtered)
	}
	got := mockGet[api.Prompt](t, e, path+"/"+second.Items[0].Id.String())
	if got.Id != second.Items[0].Id || got.Message.Content != second.Items[0].Message.Content {
		t.Fatalf("unexpected prompt: %+v", got)
	}
	mockError(t, e, http.MethodGet, path+"/"+unknownPromptID, "", nil, http.StatusNotFound, "PROMPT_NOT_FOUND", "")
	for query, field := range map[string]string{
		"limit=0": "limit", "limit=101": "limit", "limit=bad": "limit",
		"cursor=": "cursor", "cursor=-1": "cursor", "cursor=bad": "cursor",
	} {
		mockError(t, e, http.MethodGet, path+"?"+query, "", nil, http.StatusBadRequest, "INVALID_QUERY", field)
	}
	empty := mockGet[api.PromptPage](t, e, path+"?cursor=100")
	if empty.Items == nil || len(empty.Items) != 0 || empty.NextCursor != nil {
		t.Fatalf("unexpected page beyond the end: %+v", empty)
	}
}

func TestMockCreatePrompt(t *testing.T) {
	e := newMockEcho()
	const path = "/api/prompts"
	for _, tc := range []struct {
		name      string
		fields    map[string]string
		filename  string
		content   string
		anonymous bool
	}{
		{name: "anonymous by default", fields: map[string]string{"body": "A mock prompt"}, content: "A mock prompt", anonymous: true},
		{name: "named", fields: map[string]string{"body": "By a mock user", "anonymous": "FaLsE"}, content: "By a mock user"},
		{name: "image only", fields: map[string]string{"body": " \t "}, filename: "test image & caption.png", anonymous: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, contentType := mockMultipart(t, tc.fields, tc.filename)
			created := decodeMock[api.Prompt](t, mockRequest(t, e, http.MethodPost, path, contentType, body, http.StatusCreated))
			if created.Id == uuid.Nil || created.Message.Id == uuid.Nil || created.Id == created.Message.Id ||
				created.Message.Content != tc.content || (created.Message.Author == nil) != tc.anonymous {
				t.Fatalf("unexpected created prompt: %+v", created)
			}
			if tc.filename != "" {
				if created.Message.ImageUrl == nil {
					t.Fatal("image URL is missing")
				}
				imageURL, err := url.ParseRequestURI(*created.Message.ImageUrl)
				if err != nil || imageURL.Scheme != "https" || imageURL.Query().Get("text") != tc.filename {
					t.Fatalf("unexpected image URL: %s", *created.Message.ImageUrl)
				}
			}
			page := mockGet[api.PromptPage](t, e, path+"?limit=1")
			if len(page.Items) != 1 || page.Items[0].Id != created.Id {
				t.Fatalf("new prompt did not appear first: %+v", page)
			}
		})
	}
	body, contentType := mockMultipart(t, map[string]string{"body": " \n "}, "")
	mockError(t, e, http.MethodPost, path, contentType, body, http.StatusBadRequest, "INVALID_BODY", "body")
	body, contentType = mockMultipart(t, map[string]string{"body": "A prompt", "anonymous": "maybe"}, "")
	mockError(t, e, http.MethodPost, path, contentType, body, http.StatusBadRequest, "INVALID_BODY", "anonymous")
	mockError(t, e, http.MethodPost, path, "application/json", strings.NewReader(`{"body":"A prompt"}`),
		http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "")
}

func TestMockCreateAndListJokes(t *testing.T) {
	e := newMockEcho()
	prompts := mockGet[api.PromptPage](t, e, "/api/prompts?limit=1")
	if len(prompts.Items) != 1 {
		t.Fatalf("expected a prompt: %+v", prompts)
	}
	prompt := prompts.Items[0]
	path := "/api/prompts/" + prompt.Id.String() + "/jokes"
	empty := mockGet[api.JokePage](t, e, path)
	if empty.Items == nil || len(empty.Items) != 0 || empty.NextCursor != nil {
		t.Fatalf("expected empty joke list: %+v", empty)
	}
	const contentType = "Application/JSON; charset=utf-8"
	created := decodeMock[api.Joke](t, mockRequest(t, e, http.MethodPost, path, contentType,
		strings.NewReader(`{"body":"The test runner got the last word."}`), http.StatusCreated))
	if created.Id == uuid.Nil || created.Message.Id == uuid.Nil || created.Prompt.Id != prompt.Id ||
		created.Message.Author != nil || created.Message.Content != "The test runner got the last word." ||
		created.WStampCount != 0 || created.TotalStampCount != 0 {
		t.Fatalf("unexpected created joke: %+v", created)
	}
	from := url.QueryEscape(created.Message.CreatedAt.Format(time.RFC3339Nano))
	for _, listPath := range []string{path + "?from=" + from, "/api/jokes?limit=1"} {
		page := mockGet[api.JokePage](t, e, listPath)
		if len(page.Items) != 1 || page.Items[0].Id != created.Id {
			t.Fatalf("%s did not list the created joke first: %+v", listPath, page)
		}
	}
	for _, invalid := range []string{`{"body":"  "}`, `{"body":`} {
		mockError(t, e, http.MethodPost, path, contentType, strings.NewReader(invalid), http.StatusBadRequest, "INVALID_BODY", "body")
	}
	missing := "/api/prompts/" + unknownPromptID + "/jokes"
	mockError(t, e, http.MethodGet, missing, "", nil, http.StatusNotFound, "PROMPT_NOT_FOUND", "")
	mockError(t, e, http.MethodPost, missing, contentType, strings.NewReader(`{"body":"Hello"}`), http.StatusNotFound, "PROMPT_NOT_FOUND", "")
	mockError(t, e, http.MethodPost, path, "text/plain", strings.NewReader("Hello"), http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "")
}

func TestMockRankings(t *testing.T) {
	e := newMockEcho()
	byW := mockGet[api.JokePage](t, e, "/api/rankings?metric=w&limit=1")
	byTotal := mockGet[api.JokePage](t, e, "/api/rankings?metric=total&limit=1")
	defaultMetric := mockGet[api.JokePage](t, e, "/api/rankings?limit=1")
	if len(byW.Items) != 1 || len(byTotal.Items) != 1 || len(defaultMetric.Items) != 1 ||
		byW.Items[0].WStampCount != 24 || byTotal.Items[0].TotalStampCount != 45 || defaultMetric.Items[0].Id != byW.Items[0].Id {
		t.Fatalf("unexpected rankings: w=%+v total=%+v default=%+v", byW, byTotal, defaultMetric)
	}
	mockError(t, e, http.MethodGet, "/api/rankings?metric=recent", "", nil, http.StatusBadRequest, "INVALID_QUERY", "metric")
}

func TestMockSearch(t *testing.T) {
	e := newMockEcho()
	first := mockGet[api.SearchPage](t, e, "/api/search?q=KARAOKE&limit=2")
	if len(first.Items) != 2 || first.NextCursor == nil {
		t.Fatalf("unexpected search page: %+v", first)
	}
	var previous time.Time
	for _, item := range first.Items {
		hit, err := item.AsJokeHit()
		if err != nil || hit.Type != api.JokeHitTypeJoke || !strings.Contains(strings.ToLower(hit.Joke.Message.Content), "karaoke") {
			t.Fatalf("unexpected joke hit: %+v, %v", hit, err)
		}
		if !previous.IsZero() && !previous.After(hit.Joke.Message.CreatedAt) {
			t.Fatalf("search hits are out of order: %+v", first)
		}
		previous = hit.Joke.Message.CreatedAt
	}
	second := mockGet[api.SearchPage](t, e, "/api/search?q=KARAOKE&limit=2&cursor="+*first.NextCursor)
	if len(second.Items) != 1 || second.NextCursor != nil {
		t.Fatalf("unexpected second search page: %+v", second)
	}
	hit, err := second.Items[0].AsPromptHit()
	if err != nil || hit.Type != api.PromptHitTypePrompt || hit.Prompt.Id.String() != karaokePromptID {
		t.Fatalf("unexpected prompt hit: %+v, %v", hit, err)
	}
	empty := mockGet[api.SearchPage](t, e, "/api/search?q=unmatched-text")
	if empty.Items == nil || len(empty.Items) != 0 || empty.NextCursor != nil {
		t.Fatalf("unexpected empty search page: %+v", empty)
	}
	for _, path := range []string{"/api/search", "/api/search?q=", "/api/search?q=+", "/api/search/prompts?q=", "/api/search/jokes?q="} {
		mockError(t, e, http.MethodGet, path, "", nil, http.StatusBadRequest, "INVALID_QUERY", "q")
	}
}

func TestMockSearchPromptsAndJokes(t *testing.T) {
	e := newMockEcho()
	prompts := mockGet[api.PromptPage](t, e, "/api/search/prompts?q=KARAOKE&authorId="+soraAuthorID)
	if len(prompts.Items) != 1 || prompts.Items[0].Id.String() != karaokePromptID {
		t.Fatalf("unexpected prompt matches: %+v", prompts)
	}
	byJokeCount := mockGet[api.PromptPage](t, e, "/api/search/prompts?sort=jokeCount&order=asc&limit=1")
	if len(byJokeCount.Items) != 1 || byJokeCount.Items[0].Message.CreatedAt.Minute() != 4 {
		t.Fatalf("expected the prompt with no jokes on the first page: %+v", byJokeCount)
	}
	const path = "/api/search/jokes"
	query := "?promptId=" + karaokePromptID + "&minWStampCount=6&minTotalStampCount=17"
	byW := mockGet[api.JokePage](t, e, path+query+"&sort=wStampCount")
	byTotal := mockGet[api.JokePage](t, e, path+query+"&sort=totalStampCount")
	if len(byW.Items) != 3 || byW.Items[0].WStampCount != 24 || byW.Items[1].TotalStampCount != 17 ||
		len(byTotal.Items) != 3 || byTotal.Items[0].TotalStampCount != 45 {
		t.Fatalf("unexpected filtered joke matches: w=%+v total=%+v", byW, byTotal)
	}
	byTotalAscending := mockGet[api.JokePage](t, e, path+query+"&sort=totalStampCount&order=asc&limit=1")
	if len(byTotalAscending.Items) != 1 || byTotalAscending.Items[0].TotalStampCount != 17 {
		t.Fatalf("expected the fewest matching stamps first: %+v", byTotalAscending)
	}
	wantAuthor := mockGet[api.JokePage](t, e, path+query+"&q=KARAOKE&authorId="+soraAuthorID)
	if len(wantAuthor.Items) != 1 || wantAuthor.Items[0].Id != byTotal.Items[0].Id {
		t.Fatalf("unexpected matches by content and author: %+v", wantAuthor)
	}
	for query, field := range map[string]string{
		"sort=bad": "sort", "minWStampCount=-1": "minWStampCount", "minTotalStampCount=-1": "minTotalStampCount",
	} {
		mockError(t, e, http.MethodGet, path+"?"+query, "", nil, http.StatusBadRequest, "INVALID_QUERY", field)
	}
}

func TestMockSearchPeriod(t *testing.T) {
	e := newMockEcho()
	for _, tc := range []struct {
		target string
		query  string
		want   []int
	}{
		{"prompts", "from=2026-04-03T09:02:00Z&to=2026-04-03T09:04:00Z", []int{3, 2}},
		{"prompts", "from=2026-04-03T09:03:00Z", []int{4, 3}},
		{"prompts", "to=2026-04-03T09:03:00Z", []int{2, 1}},
		{"jokes", "from=2026-04-03T09:06:00Z&to=2026-04-03T09:08:00Z", []int{7, 6}},
		{"jokes", "from=2026-04-03T09:11:00Z", []int{12, 11}},
		{"jokes", "to=2026-04-03T09:07:00Z", []int{6, 5}},
	} {
		path := "/api/search/" + tc.target + "?" + tc.query
		page := mockGet[struct {
			Items []struct{ Message api.Message }
		}](t, e, path)
		var minutes []int
		for _, item := range page.Items {
			minutes = append(minutes, item.Message.CreatedAt.UTC().Minute())
		}
		if !slices.Equal(minutes, tc.want) {
			t.Errorf("%s: got minutes %v, want %v", path, minutes, tc.want)
		}
	}
	for _, target := range []string{"prompts", "jokes"} {
		path := "/api/search/" + target
		mockError(t, e, http.MethodGet, path+"?from=2026-04-03T09:04:00Z&to=2026-04-03T09:02:00Z", "", nil, http.StatusBadRequest, "INVALID_QUERY", "to")
	}
}

func newMockEcho() *echo.Echo {
	e := echo.New()
	e.Use(MockParameterErrors)
	api.RegisterHandlersWithBaseURL(e, NewMockHandler(), "/api")
	return e
}

func mockRequest(t *testing.T, e *echo.Echo, method, path, contentType string, body io.Reader, status int) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, body)
	if contentType != "" {
		r.Header.Set(echo.HeaderContentType, contentType)
	}
	w := httptest.NewRecorder()
	e.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s %s returned %d, want %d: %s", method, path, w.Code, status, w.Body.String())
	}
	return w
}

func mockGet[T any](t *testing.T, e *echo.Echo, path string) T {
	t.Helper()
	return decodeMock[T](t, mockRequest(t, e, http.MethodGet, path, "", nil, http.StatusOK))
}

func decodeMock[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var body T
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("could not decode %s: %v", w.Body.String(), err)
	}
	return body
}

func mockError(t *testing.T, e *echo.Echo, method, path, contentType string, body io.Reader, status int, code, field string) {
	t.Helper()
	got := decodeMock[api.Error](t, mockRequest(t, e, method, path, contentType, body, status))
	if got.Code != code || got.Message == "" || (field != "" && (got.Field == nil || *got.Field != field)) {
		t.Fatalf("%s %s returned %+v, want code %q and field %q", method, path, got, code, field)
	}
}

func mockMultipart(t *testing.T, fields map[string]string, filename string) (*bytes.Buffer, string) {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	for name, value := range fields {
		if err := w.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	if filename != "" {
		part, err := w.CreateFormFile("image", filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(part, "mock image contents"); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return &body, w.FormDataContentType()
}
