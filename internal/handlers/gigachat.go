package handlers

import (
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"bitbucket.org/fatum12/oddbot-go/internal/services/gigachat"
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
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
	b.AddCommand(bot.Command{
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

	resp, err := h.client.SingleCompletion(update.Context(), query)
	if err != nil {
		return
	}
	if len(resp.Choices) == 0 {
		_, err = b.SendMessage(tu.Message(update.Message.Chat.ChatID(), "Не удалось получить ответ"))
		return
	}
	_, err = b.SendMessage(tu.Message(update.Message.Chat.ChatID(), resp.Choices[0].Message.Content))
	return
}
