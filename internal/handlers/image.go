package handlers

import (
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"bitbucket.org/fatum12/oddbot-go/internal/services/google"
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
)

type Image struct {
	client *google.Client
}

func NewImage(client *google.Client) *Image {
	return &Image{
		client: client,
	}
}

func (h *Image) Register(b *bot.Bot) {
	b.HandleCommand(bot.Command{
		Name:        "img",
		Aliases:     []string{"image"},
		Usage:       "[запрос]",
		Description: "Поиск картинок",
		Handler:     h.handle,
	})
}

func (h *Image) handle(b *bot.Bot, update telego.Update) (err error) {
	query := update.Message.Text
	if query == "" {
		_, err = b.SendMessage(tu.Message(update.Message.Chat.ChatID(), "Укажите поисковый запрос"))
		return
	}

	resp, err := h.client.Search(update.Context(), &google.SearchRequest{
		Num:        4,
		Query:      query,
		SearchType: google.SearchTypeImage,
	})
	if err != nil {
		return
	}

	switch {
	case len(resp.Items) == 0:
		_, err = b.SendMessage(tu.Message(update.Message.Chat.ChatID(), "Ничего не найдено"))
	case len(resp.Items) == 1:
		item := resp.Items[0]
		text, entities := tu.MessageEntities(tu.Entity(item.Title).TextLink(item.Image.ContextLink))
		_, err = b.SendPhoto(tu.Photo(update.Message.Chat.ChatID(), telego.InputFile{URL: item.Link}).
			WithCaption(text).
			WithCaptionEntities(entities...),
		)
	default:
		params := &telego.SendMediaGroupParams{
			ChatID: update.Message.Chat.ChatID(),
			Media:  make([]telego.InputMedia, len(resp.Items)),
		}
		for i, item := range resp.Items {
			text, entities := tu.MessageEntities(tu.Entity(item.Title).TextLink(item.Image.ContextLink))
			params.Media[i] = tu.MediaPhoto(telego.InputFile{URL: item.Link}).
				WithCaption(text).
				WithCaptionEntities(entities...)
		}
		_, err = b.SendMediaGroup(params)
	}
	return
}
