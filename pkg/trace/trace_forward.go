package trace

import "context"

// forwardSpanInput 将 SpanInput 转发到采集后端（如 OTLP exporter、Kafka 等）。
//
// TODO: 实现与 globalCtx 配置一致的导出逻辑。
func (t *TraceScrape) forwardSpanInput(ctx context.Context, span *SpanInput) error {
	return nil
}
