package handlers

import (
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"context"
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"math/rand"
)

type Coin struct {
	sides []string
}

func NewCoin() *Coin {
	return &Coin{
		sides: []string{"орёл", "решка"},
	}
}

func (h *Coin) Register(b *bot.Bot) {
	b.HandleCommand(bot.Command{
		Name:        "coin",
		Aliases:     []string{"монета"},
		Description: `Бросает монетку и возвращает "орёл" или "решка"`,
		Handler:     h.handle,
	})
}

func (h *Coin) handle(ctx context.Context, b *bot.Bot, message telego.Message) (err error) {
	res := h.sides[rand.Intn(len(h.sides))]
	_, err = b.SendMessage(ctx, tu.Message(message.Chat.ChatID(), res))
	return
}
