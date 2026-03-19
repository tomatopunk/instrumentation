package kerneltrace

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/tomatopunk/kernel-trace/pkg/check"
	"github.com/tomatopunk/kernel-trace/pkg/config"
	"github.com/tomatopunk/kernel-trace/pkg/instrumenter"
	"github.com/tomatopunk/kernel-trace/pkg/version"
)

func main() {
	lvl := slog.LevelVar{}
	lvl.Set(slog.LevelInfo)
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: &lvl,
	})))

	slog.Info("kernel trace instrumentation",
		"verson", version.Version,
		"revision", version.Revision,
	)

	if err := check.Check(); err != nil {
		slog.Error("check failed", "error", err)
		os.Exit(-1)
	}

	config, err := config.LoadConfig()
	if err != nil {
		slog.Error("wrong configuration", "error", err)
		os.Exit(-1)
	}

	err = lvl.UnmarshalText([]byte(config.LogLevel))
	if err != nil {
		slog.Error("unknown log level specified, choices are [DEBUG, INFO, WARN, ERROR]", "error", err)
		os.Exit(-1)
	}

	ctx, stopFunc := signal.NotifyContext(context.Background(), os.Interrupt, os.Kill, syscall.SIGINT, syscall.SIGTERM)
	defer stopFunc()

	if err := instrumenter.Run(ctx, config); err != nil {
		slog.Error("instrumenter run failed", "error", err)
		os.Exit(-1)
	}

	slog.Info("instrumenter run successfully")
	os.Exit(0)
}
