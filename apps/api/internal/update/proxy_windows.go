//go:build windows

package update

import (
	"net/url"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// systemProxy 读 Windows「Internet 选项」里的代理设置。
// 用 Clash / v2ray 之类工具开"系统代理"时，Go 不会自动用，这里补上，
// 更新窗口的「开启代理重试」才有可能一键生效。
func systemProxy() *url.URL {
	k, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer k.Close()

	enabled, _, err := k.GetIntegerValue("ProxyEnable")
	if err != nil || enabled == 0 {
		return nil
	}
	server, _, err := k.GetStringValue("ProxyServer")
	if err != nil || strings.TrimSpace(server) == "" {
		return nil
	}

	// ProxyServer 可能是 "127.0.0.1:7890"，也可能是 "http=...;https=..."
	chosen := ""
	if strings.Contains(server, "=") {
		for _, part := range strings.Split(server, ";") {
			kv := strings.SplitN(part, "=", 2)
			if len(kv) != 2 {
				continue
			}
			switch strings.ToLower(strings.TrimSpace(kv[0])) {
			case "https":
				chosen = kv[1]
			case "http":
				if chosen == "" {
					chosen = kv[1]
				}
			}
		}
	} else {
		chosen = server
	}
	if strings.TrimSpace(chosen) == "" {
		return nil
	}
	if !strings.Contains(chosen, "://") {
		chosen = "http://" + chosen
	}
	u, err := url.Parse(chosen)
	if err != nil || u.Host == "" {
		return nil
	}
	return u
}
