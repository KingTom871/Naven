// Package safefile 提供备份与原子写入，避免写一半留下坏文件。
package safefile

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Backup 把 src 复制到 dir 下，文件名带时间戳。返回备份路径。
func Backup(src, dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := filepath.Base(src) + ".bak-" + time.Now().Format("20060102_150405")
	dst := filepath.Join(dir, name)
	if err := Copy(src, dst); err != nil {
		return "", err
	}
	return dst, nil
}

// Copy 复制文件内容。
func Copy(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp := dst + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Sync(); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

// WriteAtomic 先写临时文件再改名，避免进程中断留下半个文件。
func WriteAtomic(dst string, data []byte) error {
	dir := filepath.Dir(dst)
	tmp, err := os.CreateTemp(dir, ".naven-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(name)
		return fmt.Errorf("写入失败: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	return os.Rename(name, dst)
}
