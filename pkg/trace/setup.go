package trace

import (
	"context"
	"fmt"

	"github.com/tomatopunk/kernel-trace/pkg/global"
)

func RunTraceScrape(ctx context.Context, globalCtx *global.ContextInfo) error {
	scrape := newTraceScrape(ctx, globalCtx)

	if err := scrape.FindAndInstrument(); err != nil {
		return fmt.Errorf("can't find target process: %w", err)
	}

	if err := scrape.ReadAndForward(ctx); err != nil {
		return fmt.Errorf("read and forward auto-instrumenter: %w", err)
	}

	if err := scrape.WaitUntilFinished(); err != nil {
		return fmt.Errorf("waiting pipeline to finish: %w", err)
	}

	return nil
}
