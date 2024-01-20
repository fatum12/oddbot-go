package bot

import "github.com/mymmrac/telego"

type HandleFunc func(*Bot, telego.Update) error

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
	Handler     HandleFunc
}
