package handler

import (
	"github.com/google/uuid"

	"github.com/traP-jp/h26w_02/backend/internal/api"
	"github.com/traP-jp/h26w_02/backend/internal/model"
)

func toAPIUser(user model.User) api.User {
	return api.User{
		DisplayName: user.DisplayName,
		Id:          user.ID,
		Name:        user.Name,
	}
}

func toAPIMessage(message model.Message) api.Message {
	type Author = struct {
		DisplayName string    `json:"displayName"`
		Id          uuid.UUID `json:"id"`
		Name        string    `json:"name"`
	}

	var author *Author

	// message.Author が nil でないときは Author を変換
	if message.Author != nil {
		user := toAPIUser(*message.Author)
		author = (*Author)(&user)
	}

	return api.Message{
		Author:    author,
		Content:   message.Content,
		CreatedAt: message.CreatedAt,
		Id:        message.ID,
		ImageUrl:  message.ImageURL,
	}
}

func toAPIPrompt(prompt model.Prompt) api.Prompt {
	return api.Prompt{
		Id:      prompt.ID,
		Message: toAPIMessage(prompt.Message),
	}
}

func toAPIJoke(joke model.Joke) api.Joke {
	return api.Joke{
		Id:              joke.ID,
		Message:         toAPIMessage(joke.Message),
		Prompt:          toAPIPrompt(*joke.Prompt),
		TotalStampCount: int(joke.TotalStampCount),
		WStampCount:     int(joke.WStampCount),
	}
}
