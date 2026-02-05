package internal

import (
	"poc-znak/internal/config"
	"poc-znak/internal/server"

	"github.com/go-core-fx/fiberfx"
	"github.com/go-core-fx/logger"
	"go.uber.org/fx"
)

func Run() {
	fx.New(
		logger.Module(),
		logger.WithFxDefaultLogger(),
		config.Module(),
		fiberfx.Module(),
		server.Module(),
	).Run()
}
