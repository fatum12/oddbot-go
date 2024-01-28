package bot

import (
	"context"
	"github.com/mymmrac/telego"
)

type HandleFunc func(*Bot, telego.Update) error
type MessageFunc func(context.Context, *Bot, telego.Message) error
type CallbackQueryFunc func(context.Context, *Bot, telego.CallbackQuery) error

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
