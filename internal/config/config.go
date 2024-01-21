package config

import (
	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
	"os"
)

func Load(path string) (cfg Config, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, errors.Wrapf(err, "read config %s", path)
	}
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return cfg, errors.Wrap(err, "unmarshal yaml")
	}
	return cfg, nil
}

type Config struct {
	Bot      Bot      `yaml:"bot"`
	Redis    Redis    `yaml:"redis"`
	Google   Google   `yaml:"google"`
	GigaChat GigaChat `yaml:"gigaChat"`
}

type Bot struct {
	Token        string  `yaml:"token"`
	Debug        bool    `yaml:"debug"`
	PrimaryChats []int64 `yaml:"primaryChats"`
	Webhook      Webhook `yaml:"webhook"`
}

type Webhook struct {
	Enabled       bool   `yaml:"enabled"`
	URL           string `yaml:"url"`
	SecretToken   string `yaml:"secretToken"`
	ListenAddress string `yaml:"listenAddress"`
}

type Redis struct {
	Address string `yaml:"address"`
	DB      int    `yaml:"db"`
}

type Google struct {
	SearchAPIKey string `yaml:"searchApiKey"`
	SearchID     string `yaml:"searchId"`
}

type GigaChat struct {
	ClientID string `yaml:"clientId"`
	Secret   string `yaml:"secret"`
}
