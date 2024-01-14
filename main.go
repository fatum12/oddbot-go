package main

import (
	"bitbucket.org/fatum12/golibs/logging"
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"bitbucket.org/fatum12/oddbot-go/internal/config"
	"bitbucket.org/fatum12/oddbot-go/internal/handlers"
	"bitbucket.org/fatum12/oddbot-go/internal/services/google"
	"bitbucket.org/fatum12/oddbot-go/internal/services/youtube"
	"flag"
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	"github.com/sirupsen/logrus"
	"os"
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

	updates, err := engine.UpdatesViaLongPolling(nil)
	if err != nil {
		return err
	}
	defer engine.StopLongPolling()

	router, err := th.NewBotHandler(engine, updates)
	if err != nil {
		return err
	}
	defer router.Stop()

	// внедряем logger
	router.Use(func(b *telego.Bot, update telego.Update, next th.Handler) {
		entry := logger.WithField(logging.FieldRequestID, update.UpdateID)
		ctx := logging.WithLogger(update.Context(), entry)
		next(b, update.WithContext(ctx))
	})

	b := bot.New(engine, router)

	googleClient := google.NewClient(cfg.Google)
	botHandlers := []bot.Handler{
		handlers.NewHelp(),
		handlers.NewPing(),
		handlers.NewImage(googleClient),
		handlers.NewCoin(),
		handlers.NewGoogle(googleClient),
		handlers.NewYouTube(youtube.NewClient(cfg.Google.SearchAPIKey)),
	}
	for _, h := range botHandlers {
		h.Register(b)
	}

	router.Start()
	return nil
}
