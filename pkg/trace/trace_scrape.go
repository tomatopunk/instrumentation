package trace

import (
	"context"
	"sync"

	"github.com/tomatopunk/kernel-trace/pkg/global"
)

type TraceScrape struct {
	spanInputCh chan SpanInput
	ctx         context.Context
	globalCtx   *global.ContextInfo
	finishs     []*Finish
	finishMu    sync.Mutex
}

func newTraceScrape(ctx context.Context, globalCtx *global.ContextInfo) *TraceScrape {
	spanInputCh := make(chan SpanInput)

	return &TraceScrape{
		spanInputCh: spanInputCh,
		ctx:         ctx,
		globalCtx:   globalCtx,
		finishs:     nil,
	}
}

// AddFinish 将 f 加入等待列表，WaitUntilFinished 会等待其 Done。
func (t *TraceScrape) AddFinish(f *Finish) {
	t.finishMu.Lock()
	defer t.finishMu.Unlock()
	t.finishs = append(t.finishs, f)
}

// waitAllFinish 等待已注册的所有 Finish 完成，或 ctx 取消。
func (t *TraceScrape) waitAllFinish(ctx context.Context) error {
	t.finishMu.Lock()
	list := make([]*Finish, len(t.finishs))
	copy(list, t.finishs)
	t.finishMu.Unlock()
	for _, f := range list {
		if err := f.Wait(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (t *TraceScrape) WaitUntilFinished() error {
	return t.waitAllFinish(t.ctx)
}

// ReadAndForward 从 BPF 读取事件，解析后送入 spanInputCh，并由后台 goroutine 转发到采集后端。
// ctx 取消时会关闭 spanInputCh 并返回。
func (t *TraceScrape) ReadAndForward(ctx context.Context) error {
	// 后台 goroutine：消费 spanInputCh 并转发
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for span := range t.spanInputCh {
			_ = t.forwardSpanInput(ctx, &span)
		}
	}()

	// 主循环：从 BPF 读事件 -> 解析 -> 送入 channel
	defer func() {
		close(t.spanInputCh)
		wg.Wait()
	}()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			raw, err := readNextEventFromBPF(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				return err
			}
			// 无数据且未出错时（如 EOF/暂时无事件）由 readNextEventFromBPF 的语义决定是否阻塞
			if len(raw) == 0 {
				continue
			}
			si, err := parseRawEventToSpanInput(raw)
			if err != nil {
				// 解析失败可记录日志后跳过，或 return err 由上层决定
				continue
			}
			select {
			case t.spanInputCh <- *si:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
}

func (t *TraceScrape) FindAndInstrument() error {
	pids, err := findTargetProcess(t.globalCtx)
	if err != nil {
		return err
	}
	for _, pid := range pids {
		if err := t.instrumentProcess(pid); err != nil {
			return err
		}
	}
	return nil
}
