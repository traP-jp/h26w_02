package handler

import (
	"github.com/google/uuid"
	"github.com/traP-jp/h26w_02/backend/internal/api"
	"github.com/traP-jp/h26w_02/backend/internal/model"
)

// messageAuthor matches the anonymous struct in the generated Message model.
type messageAuthor = struct {
	DisplayName string    `json:"displayName"`
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
}

func userDTO(u model.User) api.User {
	return api.User{Id: u.ID, Name: u.Name, DisplayName: u.DisplayName}
}

func messageDTO(m model.Message) api.Message {
	msg := api.Message{Id: m.ID, Content: m.Content, ImageUrl: m.ImageURL, CreatedAt: m.CreatedAt}
	if m.Author != nil {
		author := userDTO(*m.Author)
		msg.Author = (*messageAuthor)(&author)
	}
	return msg
}

func promptDTO(p model.Prompt) api.Prompt {
	return api.Prompt{Id: p.ID, Message: messageDTO(p.Message)}
}

// The repository excludes orphaned jokes from lists and preloads the prompt.
func jokeDTO(j model.Joke) api.Joke {
	return api.Joke{Id: j.ID, Prompt: promptDTO(*j.Prompt), Message: messageDTO(j.Message),
		WStampCount: int(j.WStampCount), TotalStampCount: int(j.TotalStampCount)}
}
