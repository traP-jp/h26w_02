package handler

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/traP-jp/h26w_02/backend/internal/api"
	"github.com/traP-jp/h26w_02/backend/internal/repository"
)

func (h *Handler) ListRankings(c *echo.Context, p api.ListRankingsParams) error {
	metric := repository.RankingW
	if p.Metric != nil {
		if !p.Metric.Valid() {
			return c.JSON(400, invalidQuery("metric", "Metric must be w or total."))
		}
		metric = repository.RankingMetric(*p.Metric)
	}
	limit, cursor, bad := pageParams(p.Limit, p.Cursor, true)
	if bad != nil {
		return c.JSON(400, bad)
	}
	items, next, err := h.repo.ListRanking(c.Request().Context(), repository.ListRankingOptions{Metric: metric, Limit: limit, Cursor: cursor})
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(http.StatusOK, jokePage(items, next))
}
