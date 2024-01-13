package bot

import (
	"bitbucket.org/fatum12/golibs/logging"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	"strings"
)

type Bot struct {
	*telego.Bot
	router   *th.BotHandler
	commands []Command
}

func New(b *telego.Bot, router *th.BotHandler) *Bot {
	return &Bot{
		Bot:    b,
		router: router,
	}
}

func (b *Bot) AddCommand(cmd Command) {
	b.handle(trimCommand(cmd.Handler), commandEqual(cmd.Name))
	for _, alias := range cmd.Aliases {
		b.handle(trimCommand(cmd.Handler), commandEqual(alias))
	}
	b.commands = append(b.commands, cmd)
}

func (b *Bot) Commands() []Command {
	return b.commands
}

func (b *Bot) handle(f HandleFunc, predicates ...th.Predicate) {
	b.router.Handle(func(_ *telego.Bot, update telego.Update) {
		if err := f(b, update); err != nil {
			logging.CtxLogger(update.Context()).Error(err)
		}
	}, predicates...)
}

func trimCommand(next HandleFunc) HandleFunc {
	return func(b *Bot, update telego.Update) error {
		if update.Message != nil && strings.HasPrefix(update.Message.Text, "/") {
			text := update.Message.Text
			pos := strings.IndexByte(text, ' ')
			if pos >= 0 {
				text = strings.TrimSpace(text[pos+1:])
			} else {
				text = ""
			}
			update.Message.Text = text
		}
		return next(b, update)
	}
}
