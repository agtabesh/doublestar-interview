//go:build wireinject
// +build wireinject

package app

import (
	"log/slog"

	"doublestar/financial/config"
	"doublestar/financial/infra"
	financialhttp "doublestar/financial/internal/financial/api/http"
	financialport "doublestar/financial/internal/financial/core/port"
	financialsrv "doublestar/financial/internal/financial/core/service"
	notiflogger "doublestar/financial/internal/financial/impl/notifier/logger"
	financialqueue "doublestar/financial/internal/financial/impl/queue/channel"
	financialsql "doublestar/financial/internal/financial/impl/repo/sql"

	"github.com/gofiber/fiber/v3"
	"github.com/google/wire"
)

var infraSet = wire.NewSet(
	infra.NewFiberApp,
	infra.NewIDGen,
	infra.NewSQLiteDB,
)

var financialSet = wire.NewSet(
	financialsql.New,
	wire.Bind(new(financialport.Repository), new(*financialsql.Repo)),
	financialsrv.New,
)

var queueSet = wire.NewSet(
	wire.Value(100),
	financialqueue.NewQueue,
	financialqueue.NewConsumer,
	wire.Bind(new(financialport.Queue), new(*financialqueue.Queue)),
)

var httpSet = wire.NewSet(
	financialhttp.New,
)

func provideNotifier(logger infra.Logger) financialport.Notifier {
	return notiflogger.New(logger)
}

func provideLogger(cfg config.Config) infra.Logger {
	l, _, err := infra.NewLogger(infra.LoggerConfig{
		Env:   cfg.Env,
		Level: slog.LevelInfo,
	})
	if err != nil {
		panic(err)
	}
	return l
}

type App struct {
	FiberApp      *fiber.App
	FinancialSrv  *financialsrv.Service
	Logger        infra.Logger
	Controller    *financialhttp.Controller
	QueueConsumer *financialqueue.Consumer
}

func InitApp(cfg config.Config) (*App, func(), error) {
	panic(wire.Build(
		infraSet,
		financialSet,
		queueSet,
		httpSet,
		provideLogger,
		provideNotifier,
		wire.Struct(new(App), "FiberApp", "FinancialSrv", "Logger", "Controller", "QueueConsumer"),
	))
}
