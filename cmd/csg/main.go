// Package main — точка входа для утилиты csg: пример использования
// пакета pkg/csg (чтение встроенной документации CSG).
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/crypto-bundle/bc-wallet-common-csg-go/pkg/csg"
)

// exampleConfig — пример конфигурации сервис-компонента для csg.New().
type exampleConfig struct {
	debug bool
}

func (c *exampleConfig) IsProd() bool  { return false }
func (c *exampleConfig) IsStage() bool { return false }
func (c *exampleConfig) IsTest() bool  { return false }
func (c *exampleConfig) IsDev() bool   { return true }
func (c *exampleConfig) IsDebug() bool { return c.debug }
func (c *exampleConfig) IsLocal() bool { return true }

// errorFormatter — адаптер над пакетным errorFormatter pkg/csg
// (defaultErrorsFmtSvc из errors_formatter.go): пакет не экспортирует
// само значение форматтера, только функции-обёртки.
type errorFormatter struct{}

func (f *errorFormatter) ErrorNoWrap(err error) error { return csg.ErrorNoWrap(err) }
func (f *errorFormatter) ErrNoWrap(err error) error   { return csg.ErrNoWrap(err) }

func (f *errorFormatter) ErrorOnly(err error, details ...string) error {
	return csg.ErrorOnly(err, details...)
}

func (f *errorFormatter) Error(err error, details ...string) error {
	return csg.Error(err, details...)
}

func (f *errorFormatter) Errorf(err error, format string, args ...interface{}) error {
	return csg.Errorf(err, format, args...)
}

func (f *errorFormatter) NewError(details ...string) error { return csg.NewError(details...) }

func (f *errorFormatter) NewErrorf(format string, args ...interface{}) error {
	return csg.NewErrorf(format, args...)
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	svc := csg.New(
		&exampleConfig{},
		&errorFormatter{},
		logger,
	)

	ctx := context.Background()

	if err := svc.Init(ctx); err != nil {
		logger.Error("csg service init failed", slog.Any("error", err))
		os.Exit(1)
	}

	if err := svc.Run(ctx); err != nil {
		logger.Error("csg service run failed", slog.Any("error", err))
		os.Exit(1)
	}
}
