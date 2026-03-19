package trace

import "context"

type Finish struct {
	name string
	done chan struct{}
}

// NewFinish 创建一个新的 Finish，用于在 RunTraceScrape 的 WaitUntilFinished 中等待完成信号。
func NewFinish(name string) *Finish {
	return &Finish{
		name: name,
		done: make(chan struct{}),
	}
}

// Done 标记该 Finish 已完成。应在插桩/采集 goroutine 退出时调用（仅调用一次，随后 close(done)）。
func (f *Finish) Done() {
	close(f.done)
}

// Wait 阻塞直到 Done 被调用或 ctx 取消。用于 WaitUntilFinished 统一等待所有 Finish。
func (f *Finish) Wait(ctx context.Context) error {
	select {
	case <-f.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
