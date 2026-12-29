package handlers

import (
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"context"
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"strings"
)

type Help struct{}

func NewHelp() *Help {
	return &Help{}
}

func (h *Help) Register(b *bot.Bot) {
	b.HandleCommand(bot.Command{
		Name:        "help",
		Aliases:     []string{"start"},
		Description: "Показать справку по всем командам",
		Handler:     h.handle,
	})
}

func (h *Help) handle(ctx context.Context, b *bot.Bot, message telego.Message) (err error) {
	var res strings.Builder
	var i int
	for _, cmd := range b.Commands() {
		if cmd.Hidden || (cmd.Primary && !b.IsPrimaryChat(message.Chat.ID)) {
			continue
		}
		if i > 0 {
			res.WriteByte('\n')
		}
		i++
		res.WriteByte('/')
		res.WriteString(cmd.Name)
		if cmd.Usage != "" {
			res.WriteByte(' ')
			res.WriteString(cmd.Usage)
		}
		res.WriteString(" - " + cmd.Description)
	}
	_, err = b.SendMessage(ctx, tu.Message(message.Chat.ChatID(), res.String()))
	return
}
