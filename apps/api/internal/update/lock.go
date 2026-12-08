package update

import (
	"fmt"
	"os"
	"time"
)

// acquireLock 防止两个实例同时安装。返回的释放函数要 defer 调用。
func acquireLock(path string) (func(), error) {
	for attempt := 0; attempt < 2; attempt++ {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			_, _ = fmt.Fprintf(f, "%d %s\n", os.Getpid(), time.Now().Format(time.RFC3339))
			_ = f.Close()
			return func() { _ = os.Remove(path) }, nil
		}
		if st, serr := os.Stat(path); serr == nil && time.Since(st.ModTime()) > 10*time.Minute {
			_ = os.Remove(path)
			continue
		}
		return nil, err
	}
	return nil, errf(CodeInstall, "另一个 Naven 正在安装更新", "等它装完再试")
}
