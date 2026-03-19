package instrumenter

import (
	"context"
	"fmt"

	"github.com/tomatopunk/kernel-trace/pkg/config"
	"github.com/tomatopunk/kernel-trace/pkg/global"
	"github.com/tomatopunk/kernel-trace/pkg/trace"
	"golang.org/x/sync/errgroup"
)

func Run(ctx context.Context, config *config.Config) error {
	g, ctx := errgroup.WithContext(ctx)

	globalCtx := global.NewContextInfo(config)

	g.Go(func() error {
		if err := trace.RunTraceScrape(ctx, globalCtx); err != nil {
			return fmt.Errorf("trace scrape failed: %w", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return fmt.Errorf("instrumenter run failed: %w", err)
	}
	return nil
}
