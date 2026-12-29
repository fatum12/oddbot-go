package handlers

import (
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"bitbucket.org/fatum12/oddbot-go/internal/cache"
	"bitbucket.org/fatum12/oddbot-go/internal/services/youtube"
	"context"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/pkg/errors"
	"strconv"
	"time"
	"unicode/utf8"
)

type YouTube struct {
	client *youtube.Client
	cache  cache.IStore
	slider *bot.Slider
}

func NewYouTube(client *youtube.Client, cacheStore cache.IStore) *YouTube {
	return &YouTube{
		client: client,
		cache:  cacheStore,
		slider: bot.NewSlider("youtube"),
	}
}

func (h *YouTube) Register(b *bot.Bot) {
	b.HandleCommand(bot.Command{
		Name:        "youtube",
		Aliases:     []string{"yt"},
		Usage:       "[запрос]",
		Description: "Поиск видео в YouTube",
		Handler:     h.handle,
	})
	b.HandleCallbackQuery(h.handleSlider, th.CallbackDataPrefix(h.slider.Prefix()))
	b.HandleInlineQueryCommand(h.handleInlineQuery, "youtube")
	b.HandleInlineQueryCommand(h.handleInlineQuery, "yt")
}

func (h *YouTube) handle(ctx context.Context, b *bot.Bot, message telego.Message) (err error) {
	query := message.Text
	if query == "" {
		_, err = b.SendMessage(ctx, tu.Message(message.Chat.ChatID(), "Укажите поисковый запрос"))
		return
	}

	resp, err := h.doSearch(ctx, query)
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

func (h *YouTube) handleSlider(ctx context.Context, b *bot.Bot, callbackQuery telego.CallbackQuery) (err error) {
	page, msgIDStr, err := h.slider.ParseCallbackData(callbackQuery.Data)
	if err != nil {
		return
	}
	if msgIDStr == "" {
		return errors.New("youtube command: empty message id in slider handler")
	}

	message := callbackQuery.Message
	chat := message.GetChat()

	var items []youtube.SearchResult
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

func (h *YouTube) buildCacheKey(chatID int64, messageIDStr string) string {
	return "res:" + strconv.FormatInt(chatID, 10) + ":" + messageIDStr
}

func (h *YouTube) renderSearchResult(result youtube.SearchResult) (string, []telego.MessageEntity) {
	return tu.MessageEntities(
		tu.Entity(result.Snippet.Title+"\n").Bold(),
		tu.Entity(result.Snippet.ChannelTitle).Italic(),
		tu.Entity("\n"+youtube.VideoURL(result.ID.VideoID)),
	)
}

func (h *YouTube) doSearch(ctx context.Context, query string) (*youtube.SearchResponse, error) {
	return h.client.Search(ctx, &youtube.SearchRequest{
		Parts:          []string{"id", "snippet"},
		MaxResults:     10,
		Query:          query,
		RegionCode:     "RU",
		Types:          []youtube.ResourceType{youtube.ResourceTypeVideo},
		VideoDimension: youtube.VideoDimension2D,
	})
}

// Обрабатывает inline поисковые запросы из строки ввода сообщения.
func (h *YouTube) handleInlineQuery(ctx context.Context, b *bot.Bot, inlineQuery telego.InlineQuery) (err error) {
	query := inlineQuery.Query
	if utf8.RuneCountInString(query) < 3 {
		// не обрабатываем слишком короткие запросы
		return
	}

	resp, err := h.doSearch(ctx, query)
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
		thumbnail := item.Snippet.Thumbnails.Medium
		results[i] = tu.ResultArticle(strconv.Itoa(i), item.Snippet.Title, content).
			WithURL(youtube.VideoURL(item.ID.VideoID)).
			WithDescription(item.Snippet.Description).
			WithThumbnailURL(thumbnail.URL).
			WithThumbnailWidth(thumbnail.Width).
			WithThumbnailHeight(thumbnail.Height)
	}
	err = b.AnswerInlineQuery(ctx, &telego.AnswerInlineQueryParams{
		InlineQueryID: inlineQuery.ID,
		Results:       results,
	})
	return
}
