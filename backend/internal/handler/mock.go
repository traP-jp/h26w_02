package handler

import (
	"cmp"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/traP-jp/h26w_02/backend/internal/api"
)

var _ api.ServerInterface = (*MockHandler)(nil)

// MockHandler serves seeded data and keeps new posts in memory.
type MockHandler struct {
	mu      sync.RWMutex
	users   []api.User
	prompts []api.Prompt
	jokes   []api.Joke
}

// mockAuthor matches the anonymous struct in the generated Message model.
type mockAuthor = struct {
	DisplayName string    `json:"displayName"`
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
}

var mockUser = mockAuthor{
	Id:          uuid.MustParse("b0000000-0000-4000-8000-000000000003"),
	Name:        "mock_user",
	DisplayName: "Mock User",
}

var userNamePattern = regexp.MustCompile(`^([a-zA-Z0-9_-]{1,32}|Webhook#[a-zA-Z0-9_-]{22})$`)

func NewMockHandler() *MockHandler {
	sora := &mockAuthor{
		Id:          uuid.MustParse("b0000000-0000-4000-8000-000000000001"),
		Name:        "sora",
		DisplayName: "そら",
	}
	ren := &mockAuthor{
		Id:          uuid.MustParse("b0000000-0000-4000-8000-000000000002"),
		Name:        "ren",
		DisplayName: "れん",
	}
	seedID := func(kind, index int) uuid.UUID {
		return uuid.MustParse(fmt.Sprintf("b000000%d-0000-4000-8000-%012d", kind, index))
	}
	seedMessage := func(index int, content string, author *mockAuthor) api.Message {
		return api.Message{
			Id:        seedID(3, index),
			Content:   content,
			Author:    author,
			CreatedAt: time.Date(2026, time.April, 3, 9, index, 0, 0, time.UTC),
		}
	}
	h := &MockHandler{
		users: []api.User{api.User(*sora), api.User(*ren), api.User(mockUser)},
		prompts: []api.Prompt{
			{Id: seedID(1, 1), Message: seedMessage(1, "What's the worst song to pick at office karaoke?", sora)},
			{Id: seedID(1, 2), Message: seedMessage(2, "写真のカピバラは何を待っている？", nil)},
			{Id: seedID(1, 3), Message: seedMessage(3, "未来のコンビニでしか買えないものとは？", ren)},
			{Id: seedID(1, 4), Message: seedMessage(4, "校内放送で突然流れた謎のお知らせとは？", nil)},
		},
	}
	h.prompts[1].Message.ImageUrl = new("https://placehold.co/600x400?text=Capybara")
	seedJoke := func(index int, prompt api.Prompt, content string, author *mockAuthor, w, total int) api.Joke {
		return api.Joke{
			Id:              seedID(2, index),
			Prompt:          prompt,
			Message:         seedMessage(4+index, content, author),
			WStampCount:     w,
			TotalStampCount: total,
		}
	}
	h.jokes = []api.Joke{
		seedJoke(1, h.prompts[0], "The printer error tone (karaoke remix).", nil, 24, 32),
		seedJoke(2, h.prompts[0], "Karaoke hold music. I'll be with you in 40 minutes.", sora, 6, 45),
		seedJoke(3, h.prompts[1], "お風呂の追い焚きが終わるのを待っている。", ren, 9, 12),
		seedJoke(4, h.prompts[2], "明日の自分が温めてくれたお弁当。", nil, 3, 5),
		seedJoke(5, h.prompts[1], "となりの池の順番待ち。", nil, 0, 0),
		seedJoke(6, h.prompts[0], "My calendar reminders, performed live.", ren, 6, 17),
		seedJoke(7, h.prompts[2], "寝坊した朝だけ５分戻せるレシート。", sora, 11, 18),
		seedJoke(8, h.prompts[2], "レジ袋は昨日の自分が持っています。", nil, 1, 3),
	}
	return h
}

// MockParameterErrors formats binding errors returned by the generated routes.
func MockParameterErrors(next echo.HandlerFunc) echo.HandlerFunc {
	return func(ctx *echo.Context) error {
		err := next(ctx)
		var httpErr *echo.HTTPError
		if !errors.As(err, &httpErr) || httpErr.Code != http.StatusBadRequest {
			return err
		}
		parameter, ok := strings.CutPrefix(httpErr.Message, "Invalid format for parameter ")
		if !ok {
			return err
		}
		field, _, _ := strings.Cut(parameter, ":")
		return ctx.JSON(http.StatusBadRequest, invalidQuery(field, httpErr.Message))
	}
}

func (h *MockHandler) GetHealth(ctx *echo.Context) error {
	return ctx.JSON(http.StatusOK, struct {
		Status api.GetHealth200JSONResponseBodyStatus `json:"status"`
	}{Status: api.Ok})
}

func (h *MockHandler) ListUsers(ctx *echo.Context, params api.ListUsersParams) error {
	if params.Name == nil {
		return ctx.JSON(http.StatusOK, h.users)
	}
	name := *params.Name
	if !userNamePattern.MatchString(name) {
		return ctx.JSON(http.StatusBadRequest, invalidQuery("name", "Name must be a valid traQ username."))
	}

	users := make([]api.User, 0)
	for _, user := range h.users {
		if user.Name == name {
			users = append(users, user)
		}
	}
	return ctx.JSON(http.StatusOK, users)
}

func (h *MockHandler) GetUser(ctx *echo.Context, userId uuid.UUID) error {
	for _, user := range h.users {
		if user.Id == userId {
			return ctx.JSON(http.StatusOK, user)
		}
	}
	return ctx.JSON(http.StatusNotFound, api.Error{Code: "USER_NOT_FOUND", Message: "User was not found."})
}

func (h *MockHandler) ListPrompts(ctx *echo.Context, params api.ListPromptsParams) error {
	items := h.matchingPrompts(func(p api.Prompt) bool {
		return params.From == nil || !p.Message.CreatedAt.Before(*params.From)
	})
	return writePromptPage(ctx, items, nil, false, params.Limit, params.Cursor)
}

func (h *MockHandler) GetCurrentPrompt(ctx *echo.Context) error {
	h.mu.RLock()
	if len(h.prompts) == 0 {
		h.mu.RUnlock()
		return ctx.NoContent(http.StatusNoContent)
	}
	latest := slices.MinFunc(h.prompts, func(a, b api.Prompt) int {
		return compareNewest(a.Message.CreatedAt, a.Id, b.Message.CreatedAt, b.Id)
	})
	h.mu.RUnlock()
	return ctx.JSON(http.StatusOK, latest)
}

func (h *MockHandler) CreatePrompt(ctx *echo.Context) error {
	contentType := strings.ToLower(ctx.Request().Header.Get(echo.HeaderContentType))
	if !strings.HasPrefix(contentType, echo.MIMEMultipartForm) {
		return unsupportedMediaType(ctx, echo.MIMEMultipartForm)
	}
	if _, err := ctx.MultipartForm(); err != nil {
		return invalidBody(ctx, "body", "Provide a valid multipart form.")
	}

	body := ctx.FormValue("body")
	if strings.TrimSpace(body) == "" {
		body = ""
	}
	image, err := ctx.FormFile("image")
	if err != nil && !errors.Is(err, http.ErrMissingFile) {
		return invalidBody(ctx, "image", "Could not read the image.")
	}
	if body == "" && image == nil {
		return invalidBody(ctx, "body", "Provide a body or an image.")
	}

	anonymous := true
	switch value := strings.ToLower(ctx.FormValue("anonymous")); value {
	case "":
	case "true", "false":
		anonymous, _ = strconv.ParseBool(value)
	default:
		return invalidBody(ctx, "anonymous", "Anonymous must be true or false.")
	}
	prompt := api.Prompt{Id: uuid.New(), Message: newMessage(body, anonymous)}
	if image != nil {
		prompt.Message.ImageUrl = new("https://placehold.co/600x400?text=" + url.QueryEscape(image.Filename))
	}
	h.mu.Lock()
	h.prompts = append(h.prompts, prompt)
	h.mu.Unlock()
	return ctx.JSON(http.StatusCreated, prompt)
}

func (h *MockHandler) GetPrompt(ctx *echo.Context, promptId api.PromptId) error {
	prompt, ok := h.findPrompt(promptId)
	if !ok {
		return promptNotFound(ctx)
	}
	return ctx.JSON(http.StatusOK, prompt)
}

func (h *MockHandler) ListPromptJokes(ctx *echo.Context, promptId api.PromptId, params api.ListPromptJokesParams) error {
	if _, ok := h.findPrompt(promptId); !ok {
		return promptNotFound(ctx)
	}
	items := h.matchingJokes(func(j api.Joke) bool {
		return j.Prompt.Id == promptId && (params.From == nil || !j.Message.CreatedAt.Before(*params.From))
	})
	return writeJokePage(ctx, items, api.Newest, false, params.Limit, params.Cursor)
}

func (h *MockHandler) CreateJoke(ctx *echo.Context, promptId api.PromptId) error {
	contentType := strings.ToLower(ctx.Request().Header.Get(echo.HeaderContentType))
	if !strings.Contains(contentType, echo.MIMEApplicationJSON) {
		return unsupportedMediaType(ctx, echo.MIMEApplicationJSON)
	}
	prompt, ok := h.findPrompt(promptId)
	if !ok {
		return promptNotFound(ctx)
	}
	var req api.CreateJoke
	if err := ctx.Bind(&req); err != nil || strings.TrimSpace(req.Body) == "" {
		return invalidBody(ctx, "body", "Provide a valid JSON body with non-blank text.")
	}
	joke := api.Joke{
		Id:      uuid.New(),
		Prompt:  prompt,
		Message: newMessage(req.Body, req.Anonymous == nil || *req.Anonymous),
	}
	h.mu.Lock()
	h.jokes = append(h.jokes, joke)
	h.mu.Unlock()
	return ctx.JSON(http.StatusCreated, joke)
}

func (h *MockHandler) ListJokes(ctx *echo.Context, params api.ListJokesParams) error {
	return writeJokePage(ctx, h.matchingJokes(nil), api.Newest, false, params.Limit, params.Cursor)
}

func (h *MockHandler) ListRankings(ctx *echo.Context, params api.ListRankingsParams) error {
	metric := api.W
	if params.Metric != nil {
		metric = *params.Metric
		if !metric.Valid() {
			return ctx.JSON(http.StatusBadRequest, invalidQuery("metric", "Metric must be w or total."))
		}
	}
	sort := api.WStampCount
	if metric == api.Total {
		sort = api.TotalStampCount
	}
	return writeJokePage(ctx, h.matchingJokes(nil), sort, false, params.Limit, params.Cursor)
}

type searchHit struct {
	id        uuid.UUID
	createdAt time.Time
	prompt    *api.Prompt
	joke      *api.Joke
}

func (h *MockHandler) Search(ctx *echo.Context, params api.SearchParams) error {
	if strings.TrimSpace(params.Q) == "" {
		return ctx.JSON(http.StatusBadRequest, invalidQuery("q", "Provide a search query."))
	}
	query := strings.ToLower(params.Q)
	hits := make([]searchHit, 0)
	h.mu.RLock()
	for _, p := range h.prompts {
		if strings.Contains(strings.ToLower(p.Message.Content), query) {
			hits = append(hits, searchHit{id: p.Id, createdAt: p.Message.CreatedAt, prompt: &p})
		}
	}
	for _, j := range h.jokes {
		if strings.Contains(strings.ToLower(j.Message.Content), query) {
			hits = append(hits, searchHit{id: j.Id, createdAt: j.Message.CreatedAt, joke: &j})
		}
	}
	h.mu.RUnlock()
	slices.SortFunc(hits, func(a, b searchHit) int {
		return compareNewest(a.createdAt, a.id, b.createdAt, b.id)
	})
	hits, nextCursor, queryErr := paginate(hits, params.Limit, params.Cursor)
	if queryErr != nil {
		return ctx.JSON(http.StatusBadRequest, queryErr)
	}
	page := api.SearchPage{Items: make([]api.SearchPage_Items_Item, len(hits)), NextCursor: nextCursor}
	for i, hit := range hits {
		var err error
		if hit.prompt != nil {
			err = page.Items[i].FromPromptHit(api.PromptHit{Type: api.PromptHitTypePrompt, Prompt: *hit.prompt})
		} else {
			err = page.Items[i].FromJokeHit(api.JokeHit{Type: api.JokeHitTypeJoke, Joke: *hit.joke})
		}
		if err != nil {
			return ctx.JSON(http.StatusInternalServerError, api.Error{Code: "INTERNAL_ERROR", Message: "Could not encode search results."})
		}
	}
	return ctx.JSON(http.StatusOK, page)
}

func (h *MockHandler) SearchPrompts(ctx *echo.Context, params api.SearchPromptsParams) error {
	if params.Q != nil && *params.Q == "" {
		return ctx.JSON(http.StatusBadRequest, invalidQuery("q", "Search query must not be empty."))
	}
	if err := validateSearchPeriod(params.From, params.To); err != nil {
		return ctx.JSON(http.StatusBadRequest, err)
	}
	if params.Order != nil && !params.Order.Valid() {
		return ctx.JSON(http.StatusBadRequest, invalidQuery("order", "Order must be asc or desc."))
	}
	var counts map[uuid.UUID]int
	if params.Sort != nil {
		if !params.Sort.Valid() {
			return ctx.JSON(http.StatusBadRequest, invalidQuery("sort", "Sort must be createdAt or jokeCount."))
		}
		if *params.Sort == api.JokeCount {
			counts = h.countJokesByPrompt()
		}
	}
	items := h.matchingPrompts(func(p api.Prompt) bool {
		return (params.Anonymous == nil || (p.Message.Author == nil) == *params.Anonymous) &&
			matchesMessage(p.Message, params.Q, params.AuthorId, params.From, params.To)
	})
	ascending := params.Order != nil && *params.Order == api.SearchPromptsParamsOrderAsc
	return writePromptPage(ctx, items, counts, ascending, params.Limit, params.Cursor)
}

func (h *MockHandler) SearchJokes(ctx *echo.Context, params api.SearchJokesParams) error {
	if params.Q != nil && *params.Q == "" {
		return ctx.JSON(http.StatusBadRequest, invalidQuery("q", "Search query must not be empty."))
	}
	if err := validateSearchPeriod(params.From, params.To); err != nil {
		return ctx.JSON(http.StatusBadRequest, err)
	}
	if params.Order != nil && !params.Order.Valid() {
		return ctx.JSON(http.StatusBadRequest, invalidQuery("order", "Order must be asc or desc."))
	}
	if params.MinWStampCount != nil && *params.MinWStampCount < 0 {
		return ctx.JSON(http.StatusBadRequest, invalidQuery("minWStampCount", "Minimum w stamp count must be non-negative."))
	}
	if params.MinTotalStampCount != nil && *params.MinTotalStampCount < 0 {
		return ctx.JSON(http.StatusBadRequest, invalidQuery("minTotalStampCount", "Minimum total stamp count must be non-negative."))
	}
	sort := api.Newest
	if params.Sort != nil {
		sort = *params.Sort
		if !sort.Valid() {
			return ctx.JSON(http.StatusBadRequest, invalidQuery("sort", "Sort must be newest, wStampCount, or totalStampCount."))
		}
	}
	items := h.matchingJokes(func(j api.Joke) bool {
		return matchesMessage(j.Message, params.Q, params.AuthorId, params.From, params.To) &&
			(params.PromptId == nil || j.Prompt.Id == *params.PromptId) &&
			(params.MinWStampCount == nil || j.WStampCount >= *params.MinWStampCount) &&
			(params.MinTotalStampCount == nil || j.TotalStampCount >= *params.MinTotalStampCount)
	})
	ascending := params.Order != nil && *params.Order == api.SearchJokesParamsOrderAsc
	return writeJokePage(ctx, items, sort, ascending, params.Limit, params.Cursor)
}

func newMessage(body string, anonymous bool) api.Message {
	message := api.Message{Id: uuid.New(), Content: body, CreatedAt: time.Now().UTC()}
	if !anonymous {
		message.Author = &mockUser
	}
	return message
}

func (h *MockHandler) findPrompt(id api.PromptId) (api.Prompt, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, p := range h.prompts {
		if p.Id == id {
			return p, true
		}
	}
	return api.Prompt{}, false
}

// Stored posts are immutable. Only the slices change as new posts are appended.
func (h *MockHandler) matchingPrompts(match func(api.Prompt) bool) []api.Prompt {
	h.mu.RLock()
	defer h.mu.RUnlock()
	items := make([]api.Prompt, 0)
	for _, p := range h.prompts {
		if match(p) {
			items = append(items, p)
		}
	}
	return items
}

func (h *MockHandler) matchingJokes(match func(api.Joke) bool) []api.Joke {
	h.mu.RLock()
	defer h.mu.RUnlock()
	items := make([]api.Joke, 0)
	for _, j := range h.jokes {
		if match == nil || match(j) {
			items = append(items, j)
		}
	}
	return items
}

func (h *MockHandler) countJokesByPrompt() map[uuid.UUID]int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	counts := make(map[uuid.UUID]int)
	for _, joke := range h.jokes {
		counts[joke.Prompt.Id]++
	}
	return counts
}

func validateSearchPeriod(from, to *time.Time) *api.Error {
	if from != nil && to != nil && !from.Before(*to) {
		return invalidQuery("to", "End time must be after start time.")
	}
	return nil
}

func matchesMessage(message api.Message, query *api.SearchQuery, authorID *api.AuthorId, from, to *time.Time) bool {
	return (query == nil || strings.Contains(strings.ToLower(message.Content), strings.ToLower(*query))) &&
		(authorID == nil || (message.Author != nil && message.Author.Id == *authorID)) &&
		(from == nil || !message.CreatedAt.Before(*from)) &&
		(to == nil || message.CreatedAt.Before(*to))
}

func compareNewest(aTime time.Time, aID uuid.UUID, bTime time.Time, bID uuid.UUID) int {
	if order := bTime.Compare(aTime); order != 0 {
		return order
	}
	return strings.Compare(bID.String(), aID.String())
}

func reverseIfAscending(order int, ascending bool) int {
	if ascending {
		return -order
	}
	return order
}

func writePromptPage(ctx *echo.Context, items []api.Prompt, counts map[uuid.UUID]int, ascending bool, limit *api.Limit, cursor *api.Cursor) error {
	slices.SortFunc(items, func(a, b api.Prompt) int {
		if order := cmp.Compare(counts[b.Id], counts[a.Id]); order != 0 {
			return reverseIfAscending(order, ascending)
		}
		return reverseIfAscending(compareNewest(a.Message.CreatedAt, a.Id, b.Message.CreatedAt, b.Id), ascending && counts == nil)
	})
	items, nextCursor, queryErr := paginate(items, limit, cursor)
	if queryErr != nil {
		return ctx.JSON(http.StatusBadRequest, queryErr)
	}
	return ctx.JSON(http.StatusOK, api.PromptPage{Items: items, NextCursor: nextCursor})
}

func writeJokePage(ctx *echo.Context, items []api.Joke, sort api.SearchJokesParamsSort, ascending bool, limit *api.Limit, cursor *api.Cursor) error {
	slices.SortFunc(items, func(a, b api.Joke) int {
		var order int
		switch sort {
		case api.WStampCount:
			order = cmp.Compare(b.WStampCount, a.WStampCount)
		case api.TotalStampCount:
			order = cmp.Compare(b.TotalStampCount, a.TotalStampCount)
		}
		if order != 0 {
			return reverseIfAscending(order, ascending)
		}
		return reverseIfAscending(compareNewest(a.Message.CreatedAt, a.Id, b.Message.CreatedAt, b.Id), ascending && sort == api.Newest)
	})
	items, nextCursor, queryErr := paginate(items, limit, cursor)
	if queryErr != nil {
		return ctx.JSON(http.StatusBadRequest, queryErr)
	}
	return ctx.JSON(http.StatusOK, api.JokePage{Items: items, NextCursor: nextCursor})
}

func paginate[T any](items []T, limit *api.Limit, cursor *api.Cursor) ([]T, *string, *api.Error) {
	pageSize := 10
	if limit != nil {
		pageSize = *limit
		if pageSize < 1 || pageSize > 100 {
			return nil, nil, invalidQuery("limit", "Limit must be between 1 and 100.")
		}
	}
	offset := 0
	if cursor != nil {
		value, err := strconv.Atoi(*cursor)
		if err != nil || value < 0 || strings.HasPrefix(*cursor, "+") {
			return nil, nil, invalidQuery("cursor", "Cursor must be a non-negative integer offset.")
		}
		offset = value
	}
	start := min(offset, len(items))
	end := start + min(pageSize, len(items)-start)
	var nextCursor *string
	if end < len(items) {
		nextCursor = new(strconv.Itoa(end))
	}
	return items[start:end], nextCursor, nil
}

func invalidQuery(field, message string) *api.Error {
	return &api.Error{Code: "INVALID_QUERY", Field: &field, Message: message}
}

func invalidBody(ctx *echo.Context, field, message string) error {
	return ctx.JSON(http.StatusBadRequest, api.Error{Code: "INVALID_BODY", Field: &field, Message: message})
}

func unsupportedMediaType(ctx *echo.Context, mediaType string) error {
	return ctx.JSON(http.StatusUnsupportedMediaType, api.Error{
		Code: "UNSUPPORTED_MEDIA_TYPE", Message: "Content-Type must be " + mediaType + ".",
	})
}

func promptNotFound(ctx *echo.Context) error {
	return ctx.JSON(http.StatusNotFound, api.Error{Code: "PROMPT_NOT_FOUND", Message: "Prompt was not found."})
}
