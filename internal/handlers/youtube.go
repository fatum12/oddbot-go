package handlers

import (
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"bitbucket.org/fatum12/oddbot-go/internal/cache"
	"bitbucket.org/fatum12/oddbot-go/internal/services/youtube"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/pkg/errors"
	"strconv"
	"time"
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
}

func (h *YouTube) handle(b *bot.Bot, update telego.Update) (err error) {
	query := update.Message.Text
	if query == "" {
		_, err = b.SendMessage(tu.Message(update.Message.Chat.ChatID(), "Укажите поисковый запрос"))
		return
	}

	ctx := update.Context()
	resp, err := h.client.Search(ctx, &youtube.SearchRequest{
		Parts:          []string{"id", "snippet"},
		MaxResults:     10,
		Query:          query,
		RegionCode:     "RU",
		Types:          []youtube.ResourceType{youtube.ResourceTypeVideo},
		VideoDimension: youtube.VideoDimension2D,
	})
	if err != nil {
		return
	}
	if len(resp.Items) == 0 {
		_, err = b.SendMessage(tu.Message(update.Message.Chat.ChatID(), "Ничего не найдено"))
		return
	}

	msgIDStr := strconv.Itoa(update.Message.MessageID)
	cacheKey := h.buildCacheKey(update.Message.Chat.ID, msgIDStr)
	err = h.cache.Set(ctx, cacheKey, resp.Items, 20*time.Minute)
	if err != nil {
		return
	}

	result := resp.Items[0]
	params := &telego.SendMessageParams{
		ChatID: update.Message.Chat.ChatID(),
		ReplyMarkup: tu.InlineKeyboard(
			h.slider.BuildButtons(1, len(resp.Items), msgIDStr),
		),
	}
	params.Text, params.Entities = h.renderSearchResult(result)
	_, err = b.SendMessage(params)
	return
}

func (h *YouTube) handleSlider(b *bot.Bot, update telego.Update) (err error) {
	callbackQuery := update.CallbackQuery
	page, msgIDStr, err := h.slider.ParseCallbackData(callbackQuery.Data)
	if err != nil {
		return
	}
	if msgIDStr == "" {
		return errors.New("youtube command: empty message id in slider handler")
	}

	var items []youtube.SearchResult
	cacheKey := h.buildCacheKey(callbackQuery.Message.Chat.ID, msgIDStr)
	err = h.cache.Get(update.Context(), cacheKey, &items)
	if errors.Is(err, cache.ErrNotFound) {
		// данные не найдены в кеше - удаляем кнопки навигации из сообщения
		_, err = b.EditMessageReplyMarkup(&telego.EditMessageReplyMarkupParams{
			ChatID:    callbackQuery.Message.Chat.ChatID(),
			MessageID: callbackQuery.Message.MessageID,
		})
		return
	}
	if err != nil {
		return
	}

	if page <= len(items) {
		params := &telego.EditMessageTextParams{
			ChatID:    callbackQuery.Message.Chat.ChatID(),
			MessageID: callbackQuery.Message.MessageID,
			ReplyMarkup: tu.InlineKeyboard(
				h.slider.BuildButtons(page, len(items), msgIDStr),
			),
		}
		params.Text, params.Entities = h.renderSearchResult(items[page-1])
		_, err = b.EditMessageText(params)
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
		tu.Entity("\nhttps://www.youtube.com/watch?v="+result.ID.VideoID),
	)
}
