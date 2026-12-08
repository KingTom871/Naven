package update

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type backupPair struct {
	target string
	backup string
}

// installTxn 记录"旧文件挪到哪、新文件放到哪"，失败时按相反顺序还原。
type installTxn struct {
	backups []backupPair
	moved   []string
}

// installTree 把 stage 里的顶层项换进 root。旧的同名文件先改名成
// <名字>.old-<版本>，这也是 Windows 下替换正在运行的 exe 的办法。
func installTree(root, stage, current string) (*installTxn, error) {
	entries, err := os.ReadDir(stage)
	if err != nil {
		return nil, errf(CodeInstall, "读取解压目录失败", "重新下载更新").withTech("%v", err)
	}
	if len(entries) == 0 {
		return nil, errf(CodePackage, "更新包是空的", "重新下载更新")
	}

	t := &installTxn{}
	for _, e := range entries {
		name := e.Name()
		if !allowedTop[name] {
			t.Rollback()
			return nil, errf(CodePackage, "更新包里有不认识的内容："+name, "到 Releases 页面手动下载")
		}
		src := filepath.Join(stage, name)
		dst := filepath.Join(root, name)

		if _, err := os.Lstat(dst); err == nil {
			backup := dst + ".old-" + current
			_ = os.RemoveAll(backup)
			if err := os.Rename(dst, backup); err != nil {
				t.Rollback()
				return nil, errf(CodeInstall, "备份旧文件失败："+name, "关掉杀毒软件或占用文件的程序后重试").withTech("%v", err)
			}
			t.backups = append(t.backups, backupPair{target: dst, backup: backup})
		}

		if err := os.Rename(src, dst); err != nil {
			// 极少数跨盘情况（stage 和程序目录不在一个卷），退回复制
			if cerr := copyPath(src, dst); cerr != nil {
				t.Rollback()
				return nil, errf(CodeInstall, "写入新文件失败："+name, "检查磁盘空间和文件占用").withTech("%v", err)
			}
		}
		t.moved = append(t.moved, dst)
	}
	return t, nil
}

// Rollback 把新文件删掉，旧文件改回原名。任何一步失败都只记录，不掩盖原始错误。
func (t *installTxn) Rollback() {
	for i := len(t.moved) - 1; i >= 0; i-- {
		_ = os.RemoveAll(t.moved[i])
	}
	for i := len(t.backups) - 1; i >= 0; i-- {
		p := t.backups[i]
		_ = os.RemoveAll(p.target)
		_ = os.Rename(p.backup, p.target)
	}
	t.moved = nil
	t.backups = nil
}

// startNew 拉起新版本。旧进程随后退出，子进程继续用同一个控制台。
func startNew(exe string, args []string, dir string) error {
	cmd := exec.Command(exe, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Start()
}

func exeName() string {
	if runtime.GOOS == "windows" {
		return "naven.exe"
	}
	return "naven"
}

// removeBackups 删除升级留下的 *.old-<版本>。杀软可能还占着文件，重试几次，
// 删不掉就留着，下次启动再清。
func removeBackups(root, from, to string) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	suffixes := []string{".old-" + from, ".old-" + to}
	for _, e := range entries {
		name := e.Name()
		for _, suf := range suffixes {
			if strings.HasSuffix(name, suf) {
				removeWithRetry(filepath.Join(root, name))
				break
			}
		}
	}
}

func removeWithRetry(path string) {
	for i := 0; i < 6; i++ {
		if err := os.RemoveAll(path); err == nil {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// copyPath 是 os.Rename 失败时的兜底，只处理普通文件和目录。
func copyPath(src, dst string) error {
	st, err := os.Stat(src)
	if err != nil {
		return err
	}
	if st.IsDir() {
		if err := os.MkdirAll(dst, 0o755); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := copyPath(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
				return err
			}
		}
		return nil
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
