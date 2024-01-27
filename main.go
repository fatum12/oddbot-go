package main

import (
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"bitbucket.org/fatum12/oddbot-go/internal/cache"
	"bitbucket.org/fatum12/oddbot-go/internal/config"
	"bitbucket.org/fatum12/oddbot-go/internal/handlers"
	"bitbucket.org/fatum12/oddbot-go/internal/services/gigachat"
	"bitbucket.org/fatum12/oddbot-go/internal/services/google"
	"bitbucket.org/fatum12/oddbot-go/internal/services/youtube"
	"flag"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"os"
	"os/signal"
	"syscall"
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
	b, err := bot.New(cfg.Bot, logger)
	if err != nil {
		return err
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr: cfg.Redis.Address,
		DB:   cfg.Redis.DB,
	})
	cacheStore := cache.NewRedisStore(redisClient)

	googleClient := google.NewClient(cfg.Google)
	botHandlers := []bot.Handler{
		handlers.NewHelp(),
		handlers.NewPing(),
		handlers.NewCoin(),
		handlers.NewImage(googleClient),
		handlers.NewGoogle(googleClient, cacheStore.WithNamespace("cmd:google:")),
		handlers.NewYouTube(youtube.NewClient(cfg.Google.SearchAPIKey), cacheStore.WithNamespace("cmd:youtube:")),
		handlers.NewUserInfo(),
		handlers.NewGigaChat(gigachat.NewClient(cfg.GigaChat)),
	}
	for _, h := range botHandlers {
		h.Register(b)
	}

	go b.Start()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM)

	sig := <-sigChan
	logger.Info("got signal: ", sig)

	b.Stop()
	return nil
}
