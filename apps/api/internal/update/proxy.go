package update

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// newHTTPClient 每次请求都按当前代理设置新建 Transport，
// 这样用户在弹窗里改代理后不用重启程序。
func newHTTPClient(proxy string, timeout time.Duration) *http.Client {
	tr := &http.Transport{
		Proxy:                 proxyFunc(proxy),
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          4,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 25 * time.Second,
	}
	return &http.Client{Transport: tr, Timeout: timeout}
}

// proxyFunc 的优先级：用户填的代理 > 环境变量 > Windows 系统代理 > 直连。
func proxyFunc(configured string) func(*http.Request) (*url.URL, error) {
	return func(req *http.Request) (*url.URL, error) {
		// 本机地址永远直连：既避免代理软件拦本地服务，也让测试稳定
		if isLoopbackHost(req.URL.Hostname()) {
			return nil, nil
		}
		if configured != "" {
			u, err := parseProxyURL(configured)
			if err != nil {
				return nil, err
			}
			return u, nil
		}
		if u, err := http.ProxyFromEnvironment(req); u != nil || err != nil {
			return u, err
		}
		if u := systemProxy(); u != nil {
			return u, nil
		}
		return nil, nil
	}
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func parseProxyURL(s string) (*url.URL, error) {
	s = strings.TrimSpace(s)
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("代理地址格式不对：%q", s)
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https", "socks5":
		return u, nil
	default:
		return nil, fmt.Errorf("代理只支持 http / https / socks5：%q", s)
	}
}
