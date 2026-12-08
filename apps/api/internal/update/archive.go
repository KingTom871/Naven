package update

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

var allowedTop = map[string]bool{
	"naven.exe":    true,
	"version.json": true,
	"web":          true,
	"assets":       true,
	"docs":         true,
	"tools":        true,
}

const (
	maxZipEntries = 20000
	maxEntryBytes = 100 << 20
	maxTotalBytes = 300 << 20
)

// extractZip 解压更新包。只接受白名单里的顶层项，拒绝绝对路径、
// 反斜杠、..、符号链接和超大文件，防止 zip-slip 把文件写到别处。
func extractZip(zipPath, dest string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return errf(CodePackage, "更新包打不开", "重新下载更新").withTech("%v", err)
	}
	defer zr.Close()
	if len(zr.File) > maxZipEntries {
		return errf(CodePackage, "更新包文件数量异常", "到 Releases 页面手动下载")
	}

	if err := os.MkdirAll(dest, 0o755); err != nil {
		return errf(CodePackage, "解压更新包失败", "检查 work 目录是否可写").withTech("%v", err)
	}

	var total int64
	for _, f := range zr.File {
		// Windows 的 Compress-Archive 会把分隔符写成反斜杠（assets\blank.ogg），
		// 先统一成正斜杠再校验；"..\evil" 归一化后仍然会被 path.Clean 拦下。
		name := strings.ReplaceAll(f.Name, "\\", "/")
		if name == "" {
			continue
		}
		clean := path.Clean(name)
		if clean == "." {
			continue
		}
		if path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
			return errf(CodePackage, "更新包里有非法路径："+f.Name, "到 Releases 页面手动下载")
		}
		top := strings.SplitN(clean, "/", 2)[0]
		if !allowedTop[top] {
			return errf(CodePackage, "更新包里有不认识的内容："+top, "到 Releases 页面手动下载")
		}
		if f.Mode()&os.ModeSymlink != 0 {
			return errf(CodePackage, "更新包里不允许符号链接", "到 Releases 页面手动下载")
		}

		target := filepath.Join(dest, filepath.FromSlash(clean))
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return errf(CodePackage, "解压更新包失败", "检查磁盘空间").withTech("%v", err)
			}
			continue
		}
		if f.UncompressedSize64 > maxEntryBytes {
			return errf(CodePackage, "更新包里有超大文件", "到 Releases 页面手动下载")
		}
		total += int64(f.UncompressedSize64)
		if total > maxTotalBytes {
			return errf(CodePackage, "更新包解压后过大", "到 Releases 页面手动下载")
		}

		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return errf(CodePackage, "解压更新包失败", "检查磁盘空间").withTech("%v", err)
		}
		if err := writeZipEntry(f, target); err != nil {
			return errf(CodePackage, "解压更新包失败", "检查磁盘空间").withTech("%v", err)
		}
	}
	return nil
}

func writeZipEntry(f *zip.File, target string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(rc, maxEntryBytes+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if n > maxEntryBytes {
		_ = os.Remove(target)
		return fmt.Errorf("entry too large")
	}
	return nil
}

// verifyStaged 确认解压出来的东西能当程序用，并且版本号和发布一致。
func verifyStaged(stage, wantVersion string) error {
	var meta struct {
		Version string `json:"version"`
	}
	raw, err := os.ReadFile(filepath.Join(stage, "version.json"))
	if err != nil {
		return errf(CodePackage, "更新包里缺少 version.json", "到 Releases 页面手动下载").withTech("%v", err)
	}
	if err := json.Unmarshal(raw, &meta); err != nil {
		return errf(CodePackage, "version.json 读不懂", "到 Releases 页面手动下载").withTech("%v", err)
	}
	if !sameVersionString(meta.Version, wantVersion) {
		return errf(CodePackage, "更新包版本和发布版本对不上", "到 Releases 页面手动下载").
			withTech("包里是 %q，发布是 %q", meta.Version, wantVersion)
	}
	if !fileExists(filepath.Join(stage, "naven.exe")) {
		return errf(CodePackage, "更新包里缺少 naven.exe", "到 Releases 页面手动下载")
	}
	if !fileExists(filepath.Join(stage, "web", "index.html")) {
		return errf(CodePackage, "更新包里缺少 web/index.html", "到 Releases 页面手动下载")
	}
	return nil
}
