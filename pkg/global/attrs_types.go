package global

// UID 唯一标识一个服务实例，用于内部组合 Instance，不导出到 metrics/traces。
type UID string

// PID 表示被插桩进程的 PID（如从 /proc 视角看到的）。
type PID int32

// ExportMode 表示遥测导出目标（traces、metrics、logs 等）。
type ExportMode uint32

const (
	ExportModeNone   ExportMode = 0
	ExportModeTraces ExportMode = 1 << iota
	ExportModeMetrics
	ExportModeLogs
)

// ExportModes 是 ExportMode 的集合，支持多目标导出。
type ExportModes struct {
	Modes ExportMode
}

// Has 报告是否包含 mode。
func (e ExportModes) Has(mode ExportMode) bool {
	return e.Modes&mode != 0
}

// Set 设置 mode。
func (e *ExportModes) Set(mode ExportMode) {
	e.Modes |= mode
}

// Feature 表示可按服务启用的功能（如 Service Graph、RED 等）。
type Feature uint32

const (
	FeatureNone Feature = 0
	FeatureServiceGraph
	FeatureRED
	// 可按需扩展
)

// Features 是按服务启用的功能集合。
type Features struct {
	Bits Feature
}

// Enabled 报告 feature 是否启用。
func (f Features) Enabled(feature Feature) bool {
	return f.Bits&feature != 0
}

// Enable 启用 feature。
func (f *Features) Enable(feature Feature) {
	f.Bits |= feature
}

// RouteMatcher 用于匹配请求路径（入站/出站/已采集路由）。
type RouteMatcher interface {
	Match(path string) bool
}

// PathTrie 用于路径聚类（如按前缀聚合路由）。本包只声明接口，具体实现由调用方提供。
type PathTrie interface {
	// Add 添加路径并返回聚类后的 route 名。
	Add(path string) string
}

// Sampler 决定是否对当前 span 采样。与 OpenCensus/OpenTelemetry 的 Sampler 概念对齐，但不依赖其包。
type Sampler interface {
	// Sample 返回 true 表示应采样。
	Sample() bool
}

// SamplerFunc 将函数适配为 Sampler。
type SamplerFunc func() bool

func (f SamplerFunc) Sample() bool {
	if f == nil {
		return true
	}
	return f()
}

// idFlags 内部标志位，不导出到外部。
type idFlags uint32
