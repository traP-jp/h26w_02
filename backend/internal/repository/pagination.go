package repository

import (
	"errors"

	"gorm.io/gorm"

	"github.com/traP-jp/h26w_02/backend/internal/model"
)

// cursor の共通処理
// いい感じの query を作る
func applyPagination(
	query *gorm.DB,
	cursor *model.Cursor,
	idColumn string,  // 検索順にする Column (id)
	stampColumn string,  // 検索順に使っているスタンプ
) (*gorm.DB, error) {
	if cursor != nil {
		// cursor が存在するとき
		condition := `messages.created_at < ?
			OR (messages.created_at = ? AND ` + idColumn + ` < ?)`

		if stampColumn == "" {
			// スタンプの条件がないとき
			// `messages.created_At < {{ cursor.CreatedAt }}
			// OR (message.created_At = {{ cursor.CreatedAt }} AND` + {{ idColumn }} + `< {{ cursor.ID }})`
			// 的な絞り込み
			query = query.Where(
				"("+condition+")",
				cursor.CreatedAt,
				cursor.CreatedAt,
				cursor.ID,
			)

		} else {
			// スタンプの条件があるとき

			// stampColumn があるときは StampCount が必須
			if cursor.StampCount == nil {
				return nil, errors.New("stamp count is required in cursor")
			}

			// `( {{ stampColumn }} < {{ *cursor.StampCount }}
			// OR ( {{ stampColumn }} = {{ *cursor.StampCount }} AND ( {{ condition }} )))`
			// 的な絞り込み
			query = query.Where(
				"("+stampColumn+" < ? OR ("+
					stampColumn+" = ? AND ("+
					condition+")))",
				*cursor.StampCount,
				*cursor.StampCount,
				cursor.CreatedAt,
				cursor.CreatedAt,
				cursor.ID,
			)
		}
	}

	if stampColumn != "" {
		query = query.Order(stampColumn + " DESC")
	}

	query = query.
		Order("messages.created_at DESC").
		Order(idColumn + " DESC")

	return query, nil
}

func paginate[T model.SearchHit](
	items []T,
	limit int,
	hasMore bool,
) ([]T, *model.Cursor) {
	if len(items) > limit {
		items = items[:limit]
		hasMore = true
	}

	if !hasMore || len(items) == 0 {
		return items, nil
	}

	// この cursor には stampCount が入っていないことに注意
	cursor := items[len(items)-1].SearchCursor()

	return items, &cursor
}
