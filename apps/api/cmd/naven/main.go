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
	"naven/internal/update"
)

func main() {
	port := flag.Int("port", 8777, "监听端口")
	host := flag.String("host", "127.0.0.1", "监听地址（默认仅本机）")
	noBrowser := flag.Bool("no-browser", false, "启动后不自动打开浏览器")
	rootFlag := flag.String("root", "", "数据根目录（默认自动判断）")
	noUpdate := flag.Bool("no-update", false, "不检查也不安装更新")
	flag.Parse()

	root := *rootFlag
	if root == "" {
		root = config.ResolveRoot()
	}
	paths, err := config.NewPaths(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "初始化目录失败：%v\n", err)
		fmt.Fprintln(os.Stderr, "提示：数据目录固定为 文档\\Naven，不会使用其它位置。如果提示 Access is denied，请检查 Windows 安全中心的「受控文件夹访问」是否拦住了 naven.exe。")
		os.Exit(1)
	}

	// 更新模块只动程序目录里的程序文件；work 和文档目录的配置不会被碰。
	upd, err := update.New(update.Options{
		Root:    paths.Root,
		Dir:     paths.Update,
		Current: server.Version,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "初始化更新模块失败：%v\n", err)
		os.Exit(1)
	}

	// 离线/内网机器可以用参数或环境变量彻底关掉更新
	if !*noUpdate && os.Getenv("NAVEN_NO_UPDATE") == "" {
		applied, err := upd.ApplyPending()
		if err != nil {
			// 更新失败不能拦住程序启动，记下来继续用旧版本
			log.Printf("自动更新失败：%v", err)
		}
		if applied {
			fmt.Println("更新已安装，正在启动新版本…")
			return
		}
		upd.CleanupAfterStart()
	}

	srv, err := server.New(paths, upd)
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
	fmt.Printf("Naven %s\n程序目录：%s\n数据目录：%s\n工作区：  %s\n服务地址：%s\n",
		server.Version, paths.Root, paths.Data, paths.Work, url)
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
