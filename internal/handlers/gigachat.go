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
	"math/rand"
	"net/http"
	"path"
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

	// обрабатываем прикрепленные файлы
	attachmentID, err := h.handleFileAttachment(ctx, b, &message)
	if err != nil {
		return
	}
	if attachmentID == "" && message.ReplyToMessage != nil {
		logging.CtxLogger(ctx).Info("check attachments in replied message")
		attachmentID, err = h.handleFileAttachment(ctx, b, message.ReplyToMessage)
		if err != nil {
			return
		}
	}

	// получаем ответ нейросети
	gigaReq := &gigachat.CompletionsRequest{
		Model:        gigachat.ModelGigaChat,
		FunctionCall: gigachat.FunctionCallAuto,
	}
	gigaMessage := gigachat.ChatMessage{
		Role:    gigachat.RoleUser,
		Content: query,
	}
	if attachmentID != "" {
		gigaMessage.Attachments = append(gigaMessage.Attachments, attachmentID)
		// распределяем бесплатный лимит токенов между моделями
		models := []gigachat.Model{gigachat.ModelGigaChatPro, gigachat.ModelGigaChatMax}
		gigaReq.Model = models[rand.Intn(len(models))]
	}
	history = append(history, gigaMessage)
	gigaReq.Messages = history

	resp, err := h.client.Completions(ctx, gigaReq)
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

// Находит в сообщении фото или документ и загружает его в хранилище файлов gigachat.
func (h *GigaChat) handleFileAttachment(ctx context.Context, b *bot.Bot, message *telego.Message) (string, error) {
	if len(message.Photo) != 0 {
		return h.handlePhotoAttachment(ctx, b, message)
	}
	if message.Document == nil {
		return "", nil
	}

	logger := logging.CtxLogger(ctx)

	// проверяем прикрепленный документ
	doc := message.Document
	logger.Info("processing document attachment")
	var maxFileSize int64
	if gigachat.IsSupportedDocumentMimeType(doc.MimeType) {
		maxFileSize = gigachat.MaxDocumentSize
	} else if gigachat.IsSupportedPhotoMimeType(doc.MimeType) {
		maxFileSize = gigachat.MaxPhotoSize
	} else {
		logger.Info("unsupported document mime: ", doc.MimeType)
		return "", nil
	}
	if doc.FileSize > maxFileSize {
		logger.Info("file size too big: ", doc.FileSize)
		return "", nil
	}

	return h.reuploadAttachment(ctx, b, doc.FileID)
}

func (h *GigaChat) handlePhotoAttachment(ctx context.Context, b *bot.Bot, message *telego.Message) (string, error) {
	if len(message.Photo) == 0 {
		return "", nil
	}

	logger := logging.CtxLogger(ctx)
	logger.Info("processing photo attachments")

	// ищем фото подходящего размера
	i := len(message.Photo) - 1
	for i >= 0 {
		if message.Photo[i].FileSize <= gigachat.MaxPhotoSize {
			break
		}
		i--
	}
	if i < 0 {
		logger.Info("cannot select photo with suitable size")
		return "", nil
	}
	logger.Info("selected photo: ", message.Photo[i])

	return h.reuploadAttachment(ctx, b, message.Photo[i].FileID)
}

// Выгружает файл из telegram и загружает его в хранилище gigachat.
func (h *GigaChat) reuploadAttachment(ctx context.Context, b *bot.Bot, fileID string) (string, error) {
	logger := logging.CtxLogger(ctx)

	file, err := b.GetFile(&telego.GetFileParams{FileID: fileID})
	if err != nil {
		return "", errors.WithStack(err)
	}
	filePath := b.FileDownloadURL(file.FilePath)

	logger.Info("downloading file from telegram: ", filePath)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, filePath, nil)
	if err != nil {
		return "", errors.WithStack(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", errors.WithStack(err)
	}
	defer func() { _ = resp.Body.Close() }()
	logger.Info("response code: ", resp.StatusCode)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", errors.Errorf("invalid response code: %d", resp.StatusCode)
	}

	gigaResp, err := h.client.UploadFile(ctx, &gigachat.UploadFileRequest{
		File:     resp.Body,
		FileName: path.Base(filePath),
		Purpose:  gigachat.FilePurposeGeneral,
	})
	if err != nil {
		return "", err
	}
	logger.Info("file uploaded with id: ", gigaResp.ID)
	return gigaResp.ID, nil
}
