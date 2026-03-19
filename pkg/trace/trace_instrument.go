package trace

import (
	"github.com/tomatopunk/kernel-trace/pkg/global"
)

// findTargetProcess 查找需要被插桩的目标进程（如根据 config 中的 selector 匹配 PID 或进程特征）。
// 返回目标进程的 PID 列表或等价标识，供 instrumentProcess 使用。
//
// TODO: 实现进程发现逻辑（例如基于 cgroup、cmdline、label 等）。
func findTargetProcess(globalCtx *global.ContextInfo) ([]int, error) {
	return nil, nil
}

// instrumentProcess 对指定 PID 的进程进行插桩（例如 attach eBPF 程序、挂载 uprobe 等）。
// 成功时应创建 Finish、调用 t.AddFinish(f)，并在插桩/采集 goroutine 退出时调用 f.Done()，
// 以便 RunTraceScrape 在 WaitUntilFinished 时能等待其结束。
//
// TODO: 实现针对 pid 的插桩与 Finish 注册；在插桩生命周期结束时调用 f.Done()。
func (t *TraceScrape) instrumentProcess(pid int) error {
	return nil
}
