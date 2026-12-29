package handlers

import (
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"context"
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
)

type Ping struct{}

func NewPing() *Ping {
	return &Ping{}
}

func (h *Ping) Register(b *bot.Bot) {
	b.HandleCommand(bot.Command{
		Name:        "ping",
		Description: "Проверка доступности бота",
		Handler:     h.handle,
	})
}

func (*Ping) handle(ctx context.Context, b *bot.Bot, message telego.Message) (err error) {
	_, err = b.SendMessage(ctx, tu.Message(message.Chat.ChatID(), "pong"))
	return
}
