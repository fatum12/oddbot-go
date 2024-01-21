package handlers

import (
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"bitbucket.org/fatum12/oddbot-go/internal/services/gigachat"
	"bytes"
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/pkg/errors"
	"golang.org/x/net/html"
	"io"
	"strings"
)

type GigaChat struct {
	client *gigachat.Client
}

func NewGigaChat(client *gigachat.Client) *GigaChat {
	return &GigaChat{
		client: client,
	}
}

func (h *GigaChat) Register(b *bot.Bot) {
	b.HandleCommand(bot.Command{
		Name:        "gigachat",
		Usage:       "[запрос]",
		Description: "Отправить запрос нейросети GigaChat",
		Primary:     true,
		Handler:     h.handle,
	})
}

func (h *GigaChat) handle(b *bot.Bot, update telego.Update) (err error) {
	query := update.Message.Text
	if query == "" {
		_, err = b.SendMessage(tu.Message(update.Message.Chat.ChatID(), "Укажите запрос"))
		return
	}

	ctx := update.Context()
	resp, err := h.client.SingleCompletion(ctx, query)
	if err != nil {
		return
	}
	if len(resp.Choices) == 0 {
		_, err = b.SendMessage(tu.Message(update.Message.Chat.ChatID(), "Не удалось получить ответ"))
		return
	}
	content := resp.Choices[0].Message.Content
	imageID, err := h.findImageID(content)
	if err != nil {
		return
	}
	if imageID != "" {
		var image []byte
		image, err = h.client.GetFileContent(ctx, imageID)
		if err != nil {
			return
		}
		_, err = b.SendPhoto(tu.Photo(update.Message.Chat.ChatID(), telego.InputFile{
			File: tu.NameReader(bytes.NewReader(image), "result.jpg"),
		}))
	} else {
		_, err = b.SendMessage(tu.Message(update.Message.Chat.ChatID(), content))
	}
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
