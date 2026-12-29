package handlers

import (
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"bitbucket.org/fatum12/oddbot-go/internal/cache"
	"bitbucket.org/fatum12/oddbot-go/internal/services/google"
	"context"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/pkg/errors"
	"strconv"
	"time"
	"unicode/utf8"
)

type Google struct {
	client *google.Client
	cache  cache.IStore
	slider *bot.Slider
}

func NewGoogle(client *google.Client, cacheStore cache.IStore) *Google {
	return &Google{
		client: client,
		cache:  cacheStore,
		slider: bot.NewSlider("google"),
	}
}

func (h *Google) Register(b *bot.Bot) {
	b.HandleCommand(bot.Command{
		Name:        "google",
		Usage:       "[запрос]",
		Description: "Поиск в Google",
		Handler:     h.handleCommand,
	})
	b.HandleCallbackQuery(h.handleSlider, th.CallbackDataPrefix(h.slider.Prefix()))
	b.HandleInlineQueryCommand(h.handleInlineQuery, "google")
}

func (h *Google) handleCommand(ctx context.Context, b *bot.Bot, message telego.Message) (err error) {
	query := message.Text
	if query == "" {
		_, err = b.SendMessage(ctx, tu.Message(message.Chat.ChatID(), "Укажите поисковый запрос"))
		return
	}

	resp, err := h.client.Search(ctx, &google.SearchRequest{
		Num:   10,
		Query: query,
	})
	if err != nil {
		return
	}
	if len(resp.Items) == 0 {
		_, err = b.SendMessage(ctx, tu.Message(message.Chat.ChatID(), "Ничего не найдено"))
		return
	}

	msgIDStr := strconv.Itoa(message.MessageID)
	cacheKey := h.buildCacheKey(message.Chat.ID, msgIDStr)
	err = h.cache.Set(ctx, cacheKey, resp.Items, 20*time.Minute)
	if err != nil {
		return
	}

	result := resp.Items[0]
	params := &telego.SendMessageParams{
		ChatID: message.Chat.ChatID(),
		ReplyMarkup: tu.InlineKeyboard(
			h.slider.BuildButtons(1, len(resp.Items), msgIDStr),
		),
	}
	params.Text, params.Entities = h.renderSearchResult(result)
	_, err = b.SendMessage(ctx, params)
	return
}

func (h *Google) handleSlider(ctx context.Context, b *bot.Bot, callbackQuery telego.CallbackQuery) (err error) {
	page, msgIDStr, err := h.slider.ParseCallbackData(callbackQuery.Data)
	if err != nil {
		return
	}
	if msgIDStr == "" {
		return errors.New("google command: empty message id in slider handler")
	}

	message := callbackQuery.Message
	chat := message.GetChat()

	var items []google.SearchResult
	cacheKey := h.buildCacheKey(message.GetChat().ID, msgIDStr)
	err = h.cache.Get(ctx, cacheKey, &items)
	if errors.Is(err, cache.ErrNotFound) {
		// данные не найдены в кеше - удаляем кнопки навигации из сообщения
		_, err = b.EditMessageReplyMarkup(ctx, &telego.EditMessageReplyMarkupParams{
			ChatID:    chat.ChatID(),
			MessageID: message.GetMessageID(),
		})
		return
	}
	if err != nil {
		return
	}

	if page <= len(items) {
		params := &telego.EditMessageTextParams{
			ChatID:    chat.ChatID(),
			MessageID: message.GetMessageID(),
			ReplyMarkup: tu.InlineKeyboard(
				h.slider.BuildButtons(page, len(items), msgIDStr),
			),
		}
		params.Text, params.Entities = h.renderSearchResult(items[page-1])
		_, err = b.EditMessageText(ctx, params)
	}
	return
}

func (h *Google) buildCacheKey(chatID int64, messageIDStr string) string {
	return "res:" + strconv.FormatInt(chatID, 10) + ":" + messageIDStr
}

func (h *Google) renderSearchResult(result google.SearchResult) (string, []telego.MessageEntity) {
	return tu.MessageEntities(
		tu.Entity(result.Title).Bold().TextLink(result.Link),
		tu.Entity("\n"+result.Snippet+"\n"),
		tu.Entity(result.DisplayLink).Italic(),
	)
}

// Обрабатывает inline поисковые запросы из строки ввода сообщения.
func (h *Google) handleInlineQuery(ctx context.Context, b *bot.Bot, inlineQuery telego.InlineQuery) (err error) {
	query := inlineQuery.Query
	if utf8.RuneCountInString(query) < 3 {
		// не обрабатываем слишком короткие запросы
		return
	}

	resp, err := h.client.Search(ctx, &google.SearchRequest{
		Num:   10,
		Query: query,
	})
	if err != nil {
		return
	}
	if len(resp.Items) == 0 {
		return
	}

	results := make([]telego.InlineQueryResult, len(resp.Items))
	for i, item := range resp.Items {
		content := &telego.InputTextMessageContent{}
		content.MessageText, content.Entities = h.renderSearchResult(item)
		results[i] = tu.ResultArticle(strconv.Itoa(i), item.Title, content).
			WithURL(item.Link).
			WithDescription(item.Snippet)
	}
	err = b.AnswerInlineQuery(ctx, &telego.AnswerInlineQueryParams{
		InlineQueryID: inlineQuery.ID,
		Results:       results,
	})
	return
}
