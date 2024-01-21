package handlers

import (
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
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

func (*Ping) handle(b *bot.Bot, update telego.Update) (err error) {
	_, err = b.SendMessage(tu.Message(update.Message.Chat.ChatID(), "pong"))
	return
}
