package repository

import (
	"context"
	"errors"

	"github.com/traP-jp/h26w_02/backend/internal/model"
)

type RankingMetric string

const (
	RankingW     RankingMetric = "w"
	RankingTotal RankingMetric = "total"
)

type ListRankingOptions struct {
	Metric RankingMetric
	Limit  int
	Cursor *model.Cursor
}

func (r *Repository) ListRanking(
	ctx context.Context,
	opts ListRankingOptions,
) ([]model.Joke, *model.Cursor, error) {
	var sort JokeSort

	switch opts.Metric {
	case "", RankingW:
		sort = SortWStampCount
	case RankingTotal:
		sort = SortTotalStampCount
	default:
		return nil, nil, errors.New("invalid ranking metric")
	}

	return r.ListJokes(ctx, ListJokesOptions{
		Sort:   sort,
		Limit:  opts.Limit,
		Cursor: opts.Cursor,
	})
}
