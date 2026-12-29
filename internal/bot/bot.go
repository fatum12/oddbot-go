package bot

import (
	"bitbucket.org/fatum12/golibs/logging"
	"bitbucket.org/fatum12/oddbot-go/internal/config"
	"context"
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

	updatesCancel context.CancelFunc
	webhookServer *fasthttp.Server

	commands     []Command
	primaryChats map[int64]bool // Список основных чатов в формате map[<chat id>]true
}

func New(cfg config.Bot, logger logrus.FieldLogger) (*Bot, error) {
	engine, err := telego.NewBot(cfg.Token, telego.WithDefaultLogger(cfg.Debug, true))
	if err != nil {
		return nil, err
	}

	updatesCtx, updatesCancel := context.WithCancel(context.Background())

	var updates <-chan telego.Update
	var webhookServer *fasthttp.Server
	if cfg.Webhook.Enabled {
		logger.Info("updates via webhook")
		var u *url.URL
		u, err = url.Parse(cfg.Webhook.URL)
		if err != nil {
			updatesCancel()
			return nil, errors.Wrap(err, "parse webhook url")
		}
		webhookServer = &fasthttp.Server{}
		updates, err = engine.UpdatesViaWebhook(updatesCtx,
			// Note: If SecretToken is non-empty, it will be verified on each request
			telego.WebhookFastHTTP(webhookServer, u.Path, cfg.Webhook.SecretToken),
			// Calls SetWebhook before starting webhook
			telego.WithWebhookSet(updatesCtx, &telego.SetWebhookParams{
				URL:         cfg.Webhook.URL,
				SecretToken: cfg.Webhook.SecretToken,
			}),
		)
		if err != nil {
			updatesCancel()
			return nil, errors.Wrap(err, "updates via webhook")
		}

		// Start server for receiving requests from the Telegram
		go func() {
			logger.Info("starting webhook...")
			if e := webhookServer.ListenAndServe(cfg.Webhook.ListenAddress); e != nil {
				logger.Fatal("start webhook: ", e)
			}
		}()
	} else {
		logger.Info("updates via long polling")
		updates, err = engine.UpdatesViaLongPolling(updatesCtx, nil)
		if err != nil {
			updatesCancel()
			return nil, errors.Wrap(err, "updates via long polling")
		}
	}

	bh, err := th.NewBotHandler(engine, updates)
	if err != nil {
		updatesCancel()
		return nil, err
	}

	bh.Use(func(ctx *th.Context, update telego.Update) error {
		// внедряем logger
		entry := logger.WithField(logging.FieldRequestID, update.UpdateID)
		ctx = ctx.WithContext(logging.WithLogger(ctx.Context(), entry))

		err := ctx.Next(update)

		if update.CallbackQuery != nil {
			// отвечаем на все входящие callback query
			_ = ctx.Bot().AnswerCallbackQuery(ctx.Context(), tu.CallbackQuery(update.CallbackQuery.ID))
		}
		return err
	})

	bot := &Bot{
		Bot:           engine,
		router:        bh,
		cfg:           cfg,
		logger:        logger,
		updatesCancel: updatesCancel,
		webhookServer: webhookServer,
	}

	bot.primaryChats = make(map[int64]bool, len(cfg.PrimaryChats))
	for _, chatID := range cfg.PrimaryChats {
		bot.primaryChats[chatID] = true
	}

	return bot, nil
}

// Start запускает обработку обновлений (блокирующий вызов)
func (b *Bot) Start() error {
	b.logger.Info("starting bot handler...")
	return b.router.Start()
}

// Stop останавливает обработку обновлений
func (b *Bot) Stop(ctx context.Context) {
	if b.cfg.Webhook.Enabled {
		b.logger.Info("stopping webhook...")
		if b.updatesCancel != nil {
			b.updatesCancel()
		}
		if b.webhookServer != nil {
			if err := b.webhookServer.ShutdownWithContext(ctx); err != nil {
				b.logger.Error("stop webhook: ", err)
			}
		}
	} else {
		b.logger.Info("stopping long polling...")
		if b.updatesCancel != nil {
			b.updatesCancel()
		}
	}
	b.logger.Info("stopping bot handler...")
	if err := b.router.StopWithContext(ctx); err != nil {
		b.logger.Error("stop bot handler: ", err)
	}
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
	b.router.Handle(func(ctx *th.Context, update telego.Update) error {
		update = update.WithContext(ctx.Context())
		if err := f(b, update); err != nil {
			logging.CtxLogger(ctx.Context()).Error(err)
		}
		return nil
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
