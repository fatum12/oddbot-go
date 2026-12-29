package handlers

import (
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"bitbucket.org/fatum12/oddbot-go/internal/services/google"
	"context"
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"strconv"
	"unicode/utf8"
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
		Handler:     h.handleCommand,
	})
	b.HandleInlineQueryCommand(h.handleInlineQuery, "img")
	b.HandleInlineQueryCommand(h.handleInlineQuery, "image")
}

func (h *Image) handleCommand(ctx context.Context, b *bot.Bot, message telego.Message) (err error) {
	query := message.Text
	if query == "" {
		_, err = b.SendMessage(ctx, tu.Message(message.Chat.ChatID(), "Укажите поисковый запрос"))
		return
	}

	resp, err := h.client.Search(ctx, &google.SearchRequest{
		Num:        4,
		Query:      query,
		SearchType: google.SearchTypeImage,
	})
	if err != nil {
		return
	}

	switch {
	case len(resp.Items) == 0:
		_, err = b.SendMessage(ctx, tu.Message(message.Chat.ChatID(), "Ничего не найдено"))
	case len(resp.Items) == 1:
		item := resp.Items[0]
		text, entities := h.makeImageCaption(item)
		_, err = b.SendPhoto(ctx, tu.Photo(message.Chat.ChatID(), telego.InputFile{URL: item.Link}).
			WithCaption(text).
			WithCaptionEntities(entities...),
		)
	default:
		params := &telego.SendMediaGroupParams{
			ChatID: message.Chat.ChatID(),
			Media:  make([]telego.InputMedia, len(resp.Items)),
		}
		for i, item := range resp.Items {
			text, entities := h.makeImageCaption(item)
			params.Media[i] = tu.MediaPhoto(telego.InputFile{URL: item.Link}).
				WithCaption(text).
				WithCaptionEntities(entities...)
		}
		_, err = b.SendMediaGroup(ctx, params)
	}
	return
}

// Обрабатывает inline поисковые запросы из строки ввода сообщения.
func (h *Image) handleInlineQuery(ctx context.Context, b *bot.Bot, inlineQuery telego.InlineQuery) (err error) {
	query := inlineQuery.Query
	if utf8.RuneCountInString(query) < 3 {
		// не обрабатываем слишком короткие запросы
		return
	}

	resp, err := h.client.Search(ctx, &google.SearchRequest{
		Num:        10,
		Query:      query,
		SearchType: google.SearchTypeImage,
		FileType:   "jpeg", // telegram api: Photo must be in JPEG format
	})
	if err != nil {
		return
	}
	if len(resp.Items) == 0 {
		return
	}

	results := make([]telego.InlineQueryResult, len(resp.Items))
	for i, item := range resp.Items {
		results[i] = tu.ResultPhoto(strconv.Itoa(i), item.Link, item.Image.ThumbnailLink).
			WithPhotoHeight(item.Image.Height).
			WithPhotoWidth(item.Image.Width)
	}

	err = b.AnswerInlineQuery(ctx, &telego.AnswerInlineQueryParams{
		InlineQueryID: inlineQuery.ID,
		Results:       results,
	})
	return
}

func (h *Image) makeImageCaption(item google.SearchResult) (string, []telego.MessageEntity) {
	return tu.MessageEntities(tu.Entity(item.Title).TextLink(item.Image.ContextLink))
}
