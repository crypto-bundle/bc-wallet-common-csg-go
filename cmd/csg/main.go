// Package main — точка входа для утилиты csg: пример использования
// пакета pkg/csg (чтение встроенной документации CSG).
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"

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

// exampleErrorFormatter — пример форматтера ошибок для csg.New().
type exampleErrorFormatter struct{}

func (f *exampleErrorFormatter) ErrorNoWrap(err error) error { return err }
func (f *exampleErrorFormatter) ErrNoWrap(err error) error   { return err }

func (f *exampleErrorFormatter) ErrorOnly(err error, details ...string) error {
	return fmt.Errorf("%w: %s", err, strings.Join(details, ": "))
}

func (f *exampleErrorFormatter) Error(err error, details ...string) error {
	return f.ErrorOnly(err, details...)
}

func (f *exampleErrorFormatter) Errorf(err error, format string, args ...interface{}) error {
	return fmt.Errorf("%w: %s", err, fmt.Sprintf(format, args...))
}

func (f *exampleErrorFormatter) NewError(details ...string) error {
	return fmt.Errorf("%s", strings.Join(details, ": "))
}

func (f *exampleErrorFormatter) NewErrorf(format string, args ...interface{}) error {
	return fmt.Errorf(format, args...)
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	svc := csg.New(
		&exampleConfig{},
		&exampleErrorFormatter{},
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
