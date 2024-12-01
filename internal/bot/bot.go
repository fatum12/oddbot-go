package bot

import (
	"bitbucket.org/fatum12/golibs/logging"
	"bitbucket.org/fatum12/oddbot-go/internal/config"
	"context"
	"github.com/fasthttp/router"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"github.com/valyala/fasthttp"
	"net/url"
	"strings"
)

type Bot struct {
	*telego.Bot
	router *th.BotHandler

	cfg    config.Bot
	logger logrus.FieldLogger

	commands     []Command
	primaryChats map[int64]bool // Список основных чатов в формате map[<chat id>]true
}

func New(cfg config.Bot, logger logrus.FieldLogger) (*Bot, error) {
	engine, err := telego.NewBot(cfg.Token, telego.WithDefaultLogger(cfg.Debug, true))
	if err != nil {
		return nil, err
	}

	var updates <-chan telego.Update
	if cfg.Webhook.Enabled {
		logger.Info("updates via webhook")
		var u *url.URL
		u, err = url.Parse(cfg.Webhook.URL)
		if err != nil {
			return nil, errors.Wrap(err, "parse webhook url")
		}
		updates, err = engine.UpdatesViaWebhook(u.Path,
			// Set fast http server that will be used to handle webhooks (default telego.FastHTTPWebhookServer)
			// Note: If SecretToken is non-empty, it will be verified on each request
			telego.WithWebhookServer(telego.FastHTTPWebhookServer{
				Logger:      engine.Logger(),
				Server:      &fasthttp.Server{},
				Router:      router.New(),
				SecretToken: cfg.Webhook.SecretToken,
			}),
			// Calls SetWebhook before starting webhook
			telego.WithWebhookSet(&telego.SetWebhookParams{
				URL:         cfg.Webhook.URL,
				SecretToken: cfg.Webhook.SecretToken,
			}),
		)
		if err != nil {
			return nil, errors.Wrap(err, "updates via webhook")
		}

		// Start server for receiving requests from the Telegram
		go func() {
			logger.Info("starting webhook...")
			if e := engine.StartWebhook(cfg.Webhook.ListenAddress); e != nil {
				logger.Fatal("start webhook: ", e)
			}
		}()
	} else {
		logger.Info("updates via long polling")
		updates, err = engine.UpdatesViaLongPolling(nil)
		if err != nil {
			return nil, errors.Wrap(err, "updates via long polling")
		}
	}

	bh, err := th.NewBotHandler(engine, updates)
	if err != nil {
		return nil, err
	}

	bh.Use(func(b *telego.Bot, update telego.Update, next th.Handler) {
		// внедряем logger
		entry := logger.WithField(logging.FieldRequestID, update.UpdateID)
		ctx := logging.WithLogger(update.Context(), entry)

		next(b, update.WithContext(ctx))

		if update.CallbackQuery != nil {
			// отвечаем на все входящие callback query
			_ = b.AnswerCallbackQuery(tu.CallbackQuery(update.CallbackQuery.ID))
		}
	})

	bot := &Bot{
		Bot:    engine,
		router: bh,
		cfg:    cfg,
		logger: logger,
	}

	bot.primaryChats = make(map[int64]bool, len(cfg.PrimaryChats))
	for _, chatID := range cfg.PrimaryChats {
		bot.primaryChats[chatID] = true
	}

	return bot, nil
}

// Start запускает обработку обновлений (блокирующий вызов)
func (b *Bot) Start() {
	b.logger.Info("starting bot handler...")
	b.router.Start()
}

// Stop останавливает обработку обновлений
func (b *Bot) Stop(ctx context.Context) {
	if b.cfg.Webhook.Enabled {
		b.logger.Info("stopping webhook...")
		if err := b.StopWebhook(); err != nil {
			b.logger.Error("stop webhook: ", err)
		}
	} else {
		b.logger.Info("stopping long polling...")
		b.StopLongPolling()
	}
	b.logger.Info("stopping bot handler...")
	b.router.StopWithContext(ctx)
	b.logger.Info("bot handler stopped")
}

func (b *Bot) IsPrimaryChat(chatID int64) bool {
	return b.primaryChats[chatID]
}

func (b *Bot) HandleCommand(cmd Command) {
	f := func(_ *Bot, update telego.Update) error {
		if cmd.Primary && !b.IsPrimaryChat(update.Message.Chat.ID) {
			return nil
		}
		update.Message.Text = TrimCommandName(update.Message.Text)
		update.Message.Caption = TrimCommandName(update.Message.Caption)
		if update.Message.Text == "" {
			update.Message.Text = update.Message.Caption
		}
		return cmd.Handler(update.Context(), b, *update.Message)
	}
	for _, alias := range append([]string{cmd.Name}, cmd.Aliases...) {
		b.handle(f, commandEqual(alias))
	}
	b.commands = append(b.commands, cmd)
}

func (b *Bot) HandleCallbackQuery(f CallbackQueryFunc, predicates ...th.Predicate) {
	b.handle(func(_ *Bot, update telego.Update) error {
		return f(update.Context(), b, *update.CallbackQuery)
	}, predicates...)
}

func (b *Bot) HandleInlineQueryCommand(f InlineQueryFunc, command string) {
	prefix := command + " "
	b.handle(func(_ *Bot, update telego.Update) error {
		// удаляем команду из запроса
		update.InlineQuery.Query = strings.TrimSpace(strings.TrimPrefix(update.InlineQuery.Query, prefix))
		return f(update.Context(), b, *update.InlineQuery)
	}, th.InlineQueryPrefix(prefix))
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

func TrimCommandName(text string) string {
	if strings.HasPrefix(text, "/") {
		pos := strings.IndexByte(text, ' ')
		if pos >= 0 {
			text = strings.TrimSpace(text[pos+1:])
		} else {
			text = ""
		}
	}
	return text
}
