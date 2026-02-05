package server

import (
	"poc-znak/internal/server/handlers/check"
	"poc-znak/internal/server/handlers/expire"

	"github.com/go-core-fx/fiberfx"
	"github.com/go-core-fx/logger"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func Module() fx.Option {
	return fx.Module(
		"server",
		logger.WithNamedLogger("server"),

		fx.Provide(func(logger *zap.Logger) fiberfx.Options {
			opts := &fiberfx.Options{}
			opts = opts.WithErrorHandler(fiberfx.NewJSONErrorHandler(logger))
			return *opts
		}),
		fx.Provide(
			check.NewHandler,
			expire.NewHandler,
			fx.Private,
		),
		fx.Invoke(func(app *fiber.App, ch *check.Handler, eh *expire.Handler) {
			group := app.Group("/api/v1/marking")
			ch.Register(group)
			eh.Register(group)
		}),
	)
}
