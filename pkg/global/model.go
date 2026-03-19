package global

// Attrs 表示单个服务实例的属性和配置，用于 trace/span 等场景。
// 所有类型均为本包或标准库自实现，不依赖 internal 或第三方 internal 包。
type Attrs struct {
	// UID 唯一标识本服务实例，不导出到 metrics/traces，仅用于组成 Instance。
	UID UID

	// Metadata 服务元数据键值对（如 service.name、k8s 标签等）。
	Metadata map[Name]string

	// ProcPID 被插桩进程的 PID（以本进程视角的 /proc 下 PID）。
	ProcPID PID

	// HostName 运行进程的主机名，可由 Pod/Node 等元数据覆盖。
	HostName string

	// EnvVars 环境变量快照，用于 enrichment。
	EnvVars map[string]string

	flags idFlags

	// ExportModes 当前启用的导出目标（traces/metrics/logs）。
	ExportModes ExportModes

	// Sampler 决定是否对 span 采样；nil 表示默认全采样。
	Sampler Sampler

	// Features 本服务启用的功能（如 Service Graph、RED 等）。
	Features Features

	// LogEnricherEnabled 是否启用 log enricher。
	LogEnricherEnabled bool

	// CustomInRouteMatcher  入站自定义路由匹配器。
	CustomInRouteMatcher RouteMatcher
	// CustomOutRouteMatcher 出站自定义路由匹配器。
	CustomOutRouteMatcher RouteMatcher
	// HarvestedRouteMatcher 已采集路由的匹配器。
	HarvestedRouteMatcher RouteMatcher
	// PathTrie 路径聚类（如按前缀聚合 route 名）。
	PathTrie PathTrie
}
