package trace

// PidInfo 表示与 span 关联的进程 PID 信息（用户态 PID、主机 PID 等）。
type PidInfo struct {
	UserPID int32
	HostPID int32
}

// DBError 表示数据库相关错误信息。
type DBError struct {
	Code string
	Msg  string
}

// SQLError 表示 SQL 执行错误详情。
type SQLError struct {
	Code   string
	State  string
	Detail string
}
