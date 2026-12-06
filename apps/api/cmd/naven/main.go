// Command naven 启动本地语音替换台服务。
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"time"

	"naven/internal/config"
	"naven/internal/server"
)

func main() {
	port := flag.Int("port", 8777, "监听端口")
	host := flag.String("host", "127.0.0.1", "监听地址（默认仅本机）")
	noBrowser := flag.Bool("no-browser", false, "启动后不自动打开浏览器")
	rootFlag := flag.String("root", "", "数据根目录（默认自动判断）")
	flag.Parse()

	root := *rootFlag
	if root == "" {
		root = config.ResolveRoot()
	}
	paths, err := config.NewPaths(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "初始化目录失败：%v\n", err)
		os.Exit(1)
	}

	srv, err := server.New(paths)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取配置失败：%v\n", err)
		os.Exit(1)
	}

	addr := fmt.Sprintf("%s:%d", *host, *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "端口 %d 起不来（可能被占用）：%v\n", *port, err)
		os.Exit(1)
	}

	url := fmt.Sprintf("http://%s/", addr)
	fmt.Printf("Naven %s\n程序目录：%s\n用户配置：%s\n工作区：  %s\n服务地址：%s\n",
		server.Version, paths.Root, paths.Config, paths.Work, url)
	fmt.Println("（Ctrl+C 结束）")

	if !*noBrowser {
		go func() {
			time.Sleep(250 * time.Millisecond)
			openBrowser(url)
		}()
	}

	if err := http.Serve(ln, srv.Handler()); err != nil {
		log.Printf("服务退出：%v", err)
	}
}

func openBrowser(url string) {
	attempts := [][]string{}
	switch runtime.GOOS {
	case "windows":
		attempts = append(attempts,
			[]string{"cmd", "/c", "start", "", url},
			[]string{"rundll32", "url.dll,FileProtocolHandler", url},
		)
	case "darwin":
		attempts = append(attempts, []string{"open", url})
	default:
		attempts = append(attempts, []string{"xdg-open", url})
	}
	for _, argv := range attempts {
		cmd := exec.Command(argv[0], argv[1:]...)
		if err := cmd.Start(); err == nil {
			return
		}
	}
	log.Printf("打不开浏览器，请手动访问 %s", url)
}
