package bot

import (
	"context"
	"github.com/mymmrac/telego"
)

type (
	HandleFunc        func(*Bot, telego.Update) error
	MessageFunc       func(context.Context, *Bot, telego.Message) error
	CallbackQueryFunc func(context.Context, *Bot, telego.CallbackQuery) error
	InlineQueryFunc   func(context.Context, *Bot, telego.InlineQuery) error
)

type Handler interface {
	Register(b *Bot)
}

type Command struct {
	Name        string
	Aliases     []string
	Usage       string
	Description string
	Hidden      bool // Команда не показывается в help
	Primary     bool // Команда доступна только в основных чатах
	Handler     MessageFunc
}
