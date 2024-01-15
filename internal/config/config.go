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
	Token   string  `yaml:"token"`
	Debug   bool    `yaml:"debug"`
	Webhook Webhook `yaml:"webhook"`
	Google  Google  `yaml:"google"`
}

type Webhook struct {
	Enabled       bool   `yaml:"enabled"`
	URL           string `yaml:"url"`
	SecretToken   string `yaml:"secretToken"`
	ListenAddress string `yaml:"listenAddress"`
}

type Google struct {
	SearchAPIKey string `yaml:"searchApiKey"`
	SearchID     string `yaml:"searchId"`
}
