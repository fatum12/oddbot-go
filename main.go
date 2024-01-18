package main

import (
	"bitbucket.org/fatum12/golibs/logging"
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"bitbucket.org/fatum12/oddbot-go/internal/config"
	"bitbucket.org/fatum12/oddbot-go/internal/handlers"
	"bitbucket.org/fatum12/oddbot-go/internal/services/google"
	"bitbucket.org/fatum12/oddbot-go/internal/services/youtube"
	"flag"
	"github.com/fasthttp/router"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"github.com/valyala/fasthttp"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	logger := logrus.StandardLogger()
	logger.SetOutput(os.Stdout)
	logger.SetLevel(logrus.DebugLevel)

	cfgPath := flag.String("config", "config.yaml", "path to configuration file")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		logger.Fatal(err)
	}

	err = startBot(cfg, logger)
	if err != nil {
		logger.Fatal(err)
	}
}

func startBot(cfg config.Config, logger logrus.FieldLogger) error {
	engine, err := telego.NewBot(cfg.Token, telego.WithDefaultLogger(cfg.Debug, true))
	if err != nil {
		return err
	}

	var updates <-chan telego.Update
	if cfg.Webhook.Enabled {
		logger.Info("updates via webhook")
		var u *url.URL
		u, err = url.Parse(cfg.Webhook.URL)
		if err != nil {
			return errors.Wrap(err, "parse webhook url")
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
			return errors.Wrap(err, "updates via webhook")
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
			return errors.Wrap(err, "updates via long polling")
		}
	}

	bh, err := th.NewBotHandler(engine, updates, th.WithStopTimeout(10*time.Second))
	if err != nil {
		return err
	}

	// внедряем logger
	bh.Use(func(b *telego.Bot, update telego.Update, next th.Handler) {
		entry := logger.WithField(logging.FieldRequestID, update.UpdateID)
		ctx := logging.WithLogger(update.Context(), entry)
		next(b, update.WithContext(ctx))
	})

	b := bot.New(engine, bh)

	googleClient := google.NewClient(cfg.Google)
	botHandlers := []bot.Handler{
		handlers.NewHelp(),
		handlers.NewPing(),
		handlers.NewImage(googleClient),
		handlers.NewCoin(),
		handlers.NewGoogle(googleClient),
		handlers.NewYouTube(youtube.NewClient(cfg.Google.SearchAPIKey)),
		handlers.NewUserInfo(),
	}
	for _, h := range botHandlers {
		h.Register(b)
	}

	logger.Info("starting bot handler...")
	go bh.Start()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM)

	sig := <-sigChan
	logger.Info("got signal: ", sig)

	if cfg.Webhook.Enabled {
		logger.Info("stopping webhook...")
		if err = engine.StopWebhook(); err != nil {
			logger.Error("stop webhook: ", err)
		}
	} else {
		logger.Info("stopping long polling...")
		engine.StopLongPolling()
	}
	logger.Info("stopping bot handler...")
	bh.Stop()
	logger.Info("bot handler stopped")

	return nil
}
