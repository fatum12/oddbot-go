package handlers

import (
	"bitbucket.org/fatum12/golibs/logging"
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"bitbucket.org/fatum12/oddbot-go/internal/cache"
	"bitbucket.org/fatum12/oddbot-go/internal/services/gigachat"
	"bytes"
	"context"
	"github.com/go-redsync/redsync/v4"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/pkg/errors"
	"golang.org/x/net/html"
	"io"
	"strconv"
	"strings"
	"time"
)

var gigachatRedrawButton = tu.InlineKeyboardButton("↻").WithCallbackData("gigachat:redraw")

type GigaChat struct {
	client *gigachat.Client
	cache  cache.IStore
	locker *redsync.Redsync
}

func NewGigaChat(client *gigachat.Client, cacheStore cache.IStore, locker *redsync.Redsync) *GigaChat {
	return &GigaChat{
		client: client,
		cache:  cacheStore,
		locker: locker,
	}
}

func (h *GigaChat) Register(b *bot.Bot) {
	b.HandleCommand(bot.Command{
		Name:        "gigachat",
		Usage:       "[запрос]",
		Description: "Отправить запрос нейросети GigaChat",
		Primary:     true,
		Handler:     h.handleMessage,
	})
	b.HandleCommand(bot.Command{
		Name:        "gigachatnew",
		Description: "Начать новый диалог",
		Primary:     true,
		Handler:     h.handleNewDialog,
	})
	b.HandleCallbackQuery(h.handleRedraw, th.CallbackDataEqual(gigachatRedrawButton.CallbackData))
}

func (h *GigaChat) handleMessage(ctx context.Context, b *bot.Bot, message telego.Message) (err error) {
	query := message.Text
	if query == "" {
		_, err = b.SendMessage(tu.Message(message.Chat.ChatID(), "Укажите запрос"))
		return
	}

	mutex, ok, err := h.lockChat(ctx, message.Chat.ID)
	if err != nil {
		return
	}
	if !ok {
		_, err = b.SendMessage(
			tu.Message(message.Chat.ChatID(), "Обрабатываю предыдущий запрос, подождите").
				WithReplyParameters(&telego.ReplyParameters{MessageID: message.MessageID}),
		)
		return
	}
	defer h.unlock(ctx, mutex)

	// загружаем историю сообщений чата
	var history []gigachat.ChatMessage
	cacheKey := h.buildHistoryCacheKey(message.Chat.ID)
	err = h.cache.Get(ctx, cacheKey, &history)
	if err != nil && !errors.Is(err, cache.ErrNotFound) {
		return
	}

	// получаем ответ нейросети
	history = append(history, gigachat.ChatMessage{
		Role:    gigachat.RoleUser,
		Content: query,
	})
	resp, err := h.client.Completions(ctx, &gigachat.CompletionsRequest{
		Messages:     history,
		FunctionCall: gigachat.FunctionCallAuto,
	})
	if err != nil {
		return
	}
	if len(resp.Choices) == 0 {
		_, err = b.SendMessage(tu.Message(message.Chat.ChatID(), "Не удалось получить ответ"))
		return
	}

	// отправляем ответ юзеру
	reply := resp.Choices[0].Message
	imageID, err := h.findImageID(reply.Content)
	if err != nil {
		return
	}
	if imageID != "" {
		var image []byte
		image, err = h.client.GetFileContent(ctx, imageID)
		if err != nil {
			return
		}
		_, err = b.SendPhoto(
			tu.Photo(message.Chat.ChatID(), telego.InputFile{
				File: tu.NameReader(bytes.NewReader(image), "result.jpg"),
			}).
				WithReplyParameters(&telego.ReplyParameters{MessageID: message.MessageID}).
				WithReplyMarkup(tu.InlineKeyboard(
					tu.InlineKeyboardRow(gigachatRedrawButton),
				)),
		)
	} else {
		_, err = b.SendMessage(tu.Message(message.Chat.ChatID(), reply.Content))
	}
	if err != nil {
		return
	}

	// сохраняем историю сообщений чата
	// TODO: с картинками история не работает
	if imageID == "" {
		history = append(history, reply)
		const historyLimit = 10
		if len(history) > historyLimit {
			history = history[len(history)-historyLimit:]
		}
		err = h.cache.Set(ctx, cacheKey, history, time.Hour)
	}
	return
}

// Начинает новый диалог, история сообщений удаляется.
func (h *GigaChat) handleNewDialog(ctx context.Context, b *bot.Bot, message telego.Message) (err error) {
	mutex, ok, err := h.lockChat(ctx, message.Chat.ID)
	if err != nil {
		return
	}
	if !ok {
		_, err = b.SendMessage(
			tu.Message(message.Chat.ChatID(), "Дождитесь ответа на предыдущий запрос").
				WithReplyParameters(&telego.ReplyParameters{MessageID: message.MessageID}),
		)
		return
	}
	defer h.unlock(ctx, mutex)

	err = h.cache.Delete(ctx, h.buildHistoryCacheKey(message.Chat.ID))
	if err != nil {
		return
	}
	_, err = b.SendMessage(tu.Message(message.Chat.ChatID(), "История сообщений удалена"))
	return
}

// Обрабатывает нажатие на inline кнопку перерисовки изображения.
func (h *GigaChat) handleRedraw(ctx context.Context, b *bot.Bot, callbackQuery telego.CallbackQuery) (err error) {
	logger := logging.CtxLogger(ctx)
	m := callbackQuery.Message
	if !m.IsAccessible() {
		logger.Info("message not accessible in callback query")
		return
	}
	message, ok := m.(*telego.Message)
	if !ok {
		return errors.New("cannot cast message to *telego.Message")
	}
	if message.ReplyToMessage == nil {
		logger.Info("empty ReplyToMessage")
		return
	}
	query := bot.TrimCommandName(message.ReplyToMessage.Text)
	if query == "" {
		logger.Info("empty query")
		return
	}

	mutex, ok, err := h.lockChat(ctx, message.Chat.ID)
	if err != nil {
		return
	}
	if !ok {
		err = b.AnswerCallbackQuery(tu.CallbackQuery(callbackQuery.ID).WithText("Обрабатываю предыдущий запрос, подождите"))
		return
	}
	defer h.unlock(ctx, mutex)

	resp, err := h.client.SingleCompletion(ctx, query)
	if err != nil {
		return
	}
	if len(resp.Choices) == 0 {
		logger.Info("empty gigachat response")
		return
	}
	reply := resp.Choices[0].Message
	imageID, err := h.findImageID(reply.Content)
	if err != nil {
		return
	}
	if imageID == "" {
		logger.Info("image id not found in gigachat response")
		_, err = b.SendMessage(tu.Message(message.Chat.ChatID(), reply.Content))
		return
	}
	var image []byte
	image, err = h.client.GetFileContent(ctx, imageID)
	if err != nil {
		return
	}
	_, err = b.EditMessageMedia(&telego.EditMessageMediaParams{
		ChatID:    message.Chat.ChatID(),
		MessageID: message.MessageID,
		Media: tu.MediaPhoto(telego.InputFile{
			File: tu.NameReader(bytes.NewReader(image), "result.jpg"),
		}),
		ReplyMarkup: tu.InlineKeyboard(
			tu.InlineKeyboardRow(gigachatRedrawButton),
		),
	})
	return
}

func (h *GigaChat) findImageID(content string) (imageID string, err error) {
	tokenizer := html.NewTokenizer(strings.NewReader(content))
	for {
		tt := tokenizer.Next()
		switch tt {
		case html.ErrorToken:
			err = tokenizer.Err()
			if errors.Is(err, io.EOF) {
				return "", nil
			}
			return "", err
		case html.StartTagToken, html.SelfClosingTagToken:
			name, hasAttr := tokenizer.TagName()
			if string(name) == "img" {
				for hasAttr {
					var key, val []byte
					key, val, hasAttr = tokenizer.TagAttr()
					if string(key) == "src" {
						return string(val), nil
					}
				}
			}
		}
	}
}

func (h *GigaChat) buildHistoryCacheKey(chatID int64) string {
	return "history:" + strconv.FormatInt(chatID, 10)
}

// Создает блокировку чата для защиты от параллельного выполнения запросов и сохранения правильного порядка сообщений в истории.
func (h *GigaChat) lockChat(ctx context.Context, chatID int64) (*redsync.Mutex, bool, error) {
	m := h.locker.NewMutex("lock:gigachat:"+strconv.FormatInt(chatID, 10), redsync.WithExpiry(time.Minute))
	err := m.TryLockContext(ctx)
	if errors.Is(err, redsync.ErrFailed) {
		// блокировка уже существует
		return nil, false, nil
	}
	return m, err == nil, errors.WithStack(err)
}

func (h *GigaChat) unlock(ctx context.Context, m *redsync.Mutex) {
	_, err := m.UnlockContext(ctx)
	if err != nil {
		logging.CtxLogger(ctx).Errorf("%+v", errors.Wrap(err, "gigachat: unlock chat"))
	}
}
