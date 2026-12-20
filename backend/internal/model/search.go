package model

// Prompt と Joke の直和型のかわり
type SearchHit interface {
	isSearchHit()
	SearchCursor() Cursor
}

func (Prompt) isSearchHit() {}
func (Joke) isSearchHit()   {}

func (p Prompt) SearchCursor() Cursor {
	return Cursor{
		ID:        p.ID,
		CreatedAt: p.Message.CreatedAt,
	}
}

func (j Joke) SearchCursor() Cursor {
	return Cursor{
		ID:        j.ID,
		CreatedAt: j.Message.CreatedAt,
	}
}
