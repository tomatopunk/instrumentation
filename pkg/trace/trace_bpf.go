package trace

import "context"

// readNextEventFromBPF 从 BPF map（或 ringbuf/perf buffer）读取下一条原始事件。
// 若无数据可读且未关闭，应阻塞或等待；ctx 取消时应返回 ctx.Err()。
// 返回的 []byte 或具体类型由你与 eBPF 侧约定（实现时可能需要通过 globalCtx 或闭包注入 map 句柄）。
//
// TODO: 与现有 eBPF 映射对接，实现读取与阻塞/超时语义。
func readNextEventFromBPF(ctx context.Context) (raw []byte, err error) {
	return nil, nil
}

// parseRawEventToSpanInput 将 readNextEventFromBPF 返回的原始数据解析为 SpanInput。
//
// TODO: 根据 EventType 与协议约定实现反序列化，填充 SpanInput 各字段。
func parseRawEventToSpanInput(raw []byte) (*SpanInput, error) {
	return nil, nil
}
