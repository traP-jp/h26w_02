package repository

import (
	"context"
	"errors"
	"sort"

	"github.com/google/uuid"

	"github.com/traP-jp/h26w_02/backend/internal/model"
)

type SearchPromptsOptions struct {
	Query    *string
	AuthorID *uuid.UUID
	Limit    int
	Cursor   *model.Cursor
}

func (r *Repository) SearchPrompts(
	ctx context.Context,
	opts SearchPromptsOptions,
) ([]model.Prompt, *model.Cursor, error) {
	return r.ListPrompts(ctx, ListPromptsOptions{
		Query:    opts.Query,
		AuthorID: opts.AuthorID,
		Limit:    opts.Limit,
		Cursor:   opts.Cursor,
	})
}

type SearchJokeOptions struct {
	Query              *string
	AuthorID           *uuid.UUID
	PromptID           *uuid.UUID
	MinWStampCount     *uint32
	MinTotalStampCount *uint32
	Sort               *JokeSort
	Limit              int
	Cursor             *model.Cursor
}

func (r *Repository) SearchJokes(
	ctx context.Context,
	opts SearchJokeOptions,
) ([]model.Joke, *model.Cursor, error) {
	sort := SortNewest

	// 新着順以外のときに sort を書き直す
	if opts.Sort != nil {
		sort = *opts.Sort
	}

	return r.ListJokes(ctx, ListJokesOptions{
		Query:              opts.Query,
		AuthorID:           opts.AuthorID,
		PromptID:           opts.PromptID,
		MinWStampCount:     opts.MinWStampCount,
		MinTotalStampCount: opts.MinTotalStampCount,
		Sort:               sort,
		Limit:              opts.Limit,
		Cursor:             opts.Cursor,
	})
}

type SearchOptions struct {
	Query  string
	Limit  int
	Cursor *model.Cursor
}

func (r *Repository) Search(
	ctx context.Context,
	opts SearchOptions,
) ([]model.SearchHit, *model.Cursor, error) {
	if opts.Limit < 1 {
		return nil, nil, errors.New("limit must be positive")
	}

	// それぞれ Search (一回 Limit でとってくる)
	prompts, promptNext, err := r.SearchPrompts(
		ctx,
		SearchPromptsOptions{
			Query:  &opts.Query,
			Limit:  opts.Limit,
			Cursor: opts.Cursor,
		},
	)

	if err != nil {
		return nil, nil, err
	}

	jokes, jokeNext, err := r.SearchJokes(
		ctx,
		SearchJokeOptions{
			Query:  &opts.Query,
			Limit:  opts.Limit,
			Cursor: opts.Cursor,
		},
	)

	if err != nil {
		return nil, nil, err
	}

	// 結果をまとめる
	hits := make([]model.SearchHit, 0, len(prompts)+len(jokes))

	for _, prompt := range prompts {
		hits = append(hits, prompt)
	}

	for _, joke := range jokes {
		hits = append(hits, joke)
	}

	// Sort
	sort.Slice(hits, func(i, j int) bool {
		a := hits[i].SearchCursor()
		b := hits[j].SearchCursor()

		// 時間が同じじゃないとき
		if !a.CreatedAt.Equal(b.CreatedAt) {
			return a.CreatedAt.After(b.CreatedAt)
		}

		return a.ID.String() > b.ID.String()
	})

	// Limit より長ければまだある、ほかにも Cursor が nil じゃなければもっとある
	hasMore := len(hits) > opts.Limit ||
		promptNext != nil ||
		jokeNext != nil

	// とりすぎたら減らす
	if len(hits) > opts.Limit {
		hits = hits[:opts.Limit]
	}

	// 次のページが必要なときの処理
	var nextCursor *model.Cursor

	if hasMore {
		cursor := hits[len(hits)-1].SearchCursor()
		nextCursor = &cursor
	}

	return hits, nextCursor, nil
}
