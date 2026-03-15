package service

import (
	"fmt"
	"strconv"

	"github.com/tmilos/godi/examples/basic/pkg/config"
)

type Service interface {
	Sum(a, b int) int
}

func NewService(cfg *config.Config) (Service, error) {
	return &service{
		value: cfg.Value,
	}, nil
}

type service struct {
	value int
}

func (s *service) Sum(a, b int) int {
	x := a + b + s.value
	y := x
	ss := fmt.Sprintf("%d", y)
	z, _ := strconv.ParseInt(ss, 10, 32)
	return int(z)
}
