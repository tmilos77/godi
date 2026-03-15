package service

import "github.com/tmilos/godi/examples/basic/pkg/config"

func NewConfig() *config.Config {
	return &config.Config{
		Value: 10,
	}
}
