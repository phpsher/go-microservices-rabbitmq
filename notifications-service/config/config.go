package config

import (
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	App struct {
		Name    string `yaml:"name"`
		Version string `yaml:"version"`
		Stage   string `yaml:"stage"`
	}

	Server struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	}

	RabbitMQ struct {
		Url string `yaml:"url"`
	}
}

func MustLoad(cfgPath string) *Config {
	var cfg Config

	err := cleanenv.ReadConfig(cfgPath, &cfg)
	if err != nil {
		panic(err)
	}

	return &cfg
}
