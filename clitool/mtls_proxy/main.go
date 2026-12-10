package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"mtlsproxy/internal/mtls"
)

func main() {
	ui := flag.String("ui", "", T("启动网页控制台，如 127.0.0.1:9000", "start web console, e.g. 127.0.0.1:9000"))
	tui := flag.Bool("tui", false, T("启动终端控制台", "start terminal console"))
	listen := flag.String("listen", "", T("监听地址，如 127.0.0.1:8080；设置后进入代理模式", "listen address, e.g. 127.0.0.1:8080; enables proxy mode"))
	target := flag.String("target", "", T("目标 mTLS 服务，如 https://api.example.com:8443", "target mTLS service, e.g. https://api.example.com:8443"))
	cert := flag.String("cert", "", T("客户端证书 PEM", "client certificate PEM"))
	key := flag.String("key", "", T("客户端私钥 PEM；省略则与 -cert 同一文件", "client private key PEM; defaults to the -cert file"))
	ca := flag.String("ca", "", T("校验服务端的 CA PEM", "CA PEM for verifying the server"))
	insecure := flag.Bool("insecure", false, T("跳过服务端证书校验", "skip server certificate verification"))
	sni := flag.String("sni", "", T("覆盖 TLS ServerName", "override TLS ServerName"))
	timeout := flag.Duration("timeout", 10*time.Second, T("握手超时", "handshake timeout"))
	method := flag.String("method", "", T("额外发 HTTP 请求，如 GET / HEAD", "send an extra HTTP request, e.g. GET / HEAD"))
	path := flag.String("path", "", T("HTTP 路径，默认 /", "HTTP path, default /"))
	jsonOut := flag.Bool("json", false, T("JSON 输出", "JSON output"))
	inspect := flag.Bool("inspect", false, T("只检查本地证书，不连接服务端", "inspect local certificates only, no connection"))
	tcpMode := flag.Bool("tcp", false, T("TCP 隧道（gRPC / 裸 TCP）；默认 HTTP 反向代理", "TCP tunnel (gRPC / raw TCP); default is HTTP reverse proxy"))
	alpn := flag.String("alpn", "", T("TLS ALPN，逗号分隔；gRPC 用 h2", "TLS ALPN, comma-separated; h2 for gRPC"))
	flag.Parse()

	if *tui {
		runTUI()
		return
	}

	if *ui != "" {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		fmt.Fprintf(os.Stderr, T("mtlsproxy 控制台 http://%s（只监听本机最安全）\n", "mtlsproxy console http://%s (localhost only is safest)\n"), *ui)
		if err := mtls.ServeControl(ctx, *ui); err != nil {
			fmt.Fprintf(os.Stderr, T("控制台运行失败: %v\n", "console failed: %v\n"), err)
			os.Exit(1)
		}
		return
	}

	if *inspect {
		if *cert == "" {
			usage(T("inspect 需要 -cert", "inspect requires -cert"))
		}
		res := mtls.Inspect(*cert, *key, *ca)
		printOut(res, mtls.FormatInspect(res), *jsonOut)
		if !res.OK {
			os.Exit(1)
		}
		return
	}

	if *target == "" {
		usage(T("需要 -target", "-target is required"))
	}
	cfg := mtls.Config{
		Target:     *target,
		CertFile:   *cert,
		KeyFile:    *key,
		CAFile:     *ca,
		Insecure:   *insecure,
		ServerName: *sni,
		Timeout:    *timeout,
		Method:     *method,
		Path:       *path,
		ALPN:       splitCSV(*alpn),
	}

	if *listen != "" {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		if *tcpMode {
			fmt.Fprintf(os.Stderr, T("mtlsproxy TCP 隧道 %s -> %s（明文接入，工具代持客户端证书）\n", "mtlsproxy TCP tunnel %s -> %s (plaintext in, client certs handled by the tool)\n"), *listen, *target)
			if err := mtls.ServeTCP(ctx, *listen, cfg); err != nil {
				fmt.Fprintf(os.Stderr, T("运行失败: %v\n", "run failed: %v\n"), err)
				os.Exit(1)
			}
			return
		}
		h, err := mtls.NewHandler(cfg, *jsonOut)
		if err != nil {
			fmt.Fprintf(os.Stderr, T("启动失败: %v\n", "start failed: %v\n"), err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, T("mtlsproxy 监听 %s，浏览器访问该地址即可打开 %s（工具代持客户端证书）\n", "mtlsproxy listening on %s; open it in a browser to visit %s (client cert handled by the tool)\n"), *listen, *target)
		if err := mtls.Serve(ctx, *listen, h); err != nil {
			fmt.Fprintf(os.Stderr, T("运行失败: %v\n", "run failed: %v\n"), err)
			os.Exit(1)
		}
		return
	}

	res := mtls.Probe(cfg)
	printOut(res, mtls.FormatProbe(res), *jsonOut)
	if !res.OK {
		os.Exit(1)
	}
}

func runTUI() {
	closeLog := redirectTUIlog()
	defer closeLog()
	ctl := mtls.NewControl()
	defer ctl.Close()
	p := tea.NewProgram(newModel(ctl), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, T("运行失败: %v\n", "run failed: %v\n"), err)
		os.Exit(1)
	}
}

// redirectTUIlog 把 log 输出写到文件：直接打到 stderr 会顶动 alt screen，把界面冲乱。
func redirectTUIlog() func() {
	path := mtls.DefaultLogPath()
	if path == "" {
		log.SetOutput(io.Discard)
		return func() {}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.SetOutput(io.Discard)
		return func() {}
	}
	if st, err := os.Stat(path); err == nil && st.Size() > 5<<20 {
		_ = os.Truncate(path, 0)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		log.SetOutput(io.Discard)
		return func() {}
	}
	log.SetOutput(f)
	return func() { _ = f.Close() }
}

func printOut(v any, text string, jsonOut bool) {
	if jsonOut {
		s, err := mtls.FormatJSON(v)
		if err != nil {
			fmt.Fprintf(os.Stderr, T("编码 JSON 失败: %v\n", "JSON encode failed: %v\n"), err)
			os.Exit(1)
		}
		fmt.Print(s)
		return
	}
	fmt.Print(text)
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func usage(msg string) {
	fmt.Fprintf(os.Stderr, "%s\n\n", msg)
	fmt.Fprint(os.Stderr, T(`用法:
  mtlsproxy -tui
  mtlsproxy -ui 127.0.0.1:9000
  mtlsproxy -target https://host:port -cert client.crt -key client.key -ca ca.crt
  mtlsproxy -listen 127.0.0.1:8000 -target https://host:port -cert client.crt -key client.key -ca ca.crt
  mtlsproxy -tcp -listen 127.0.0.1:8000 -target host:50051 -alpn h2 -cert client.crt -key client.key -ca ca.crt
  mtlsproxy -inspect -cert client.crt -key client.key -ca ca.crt

-tui 启动终端控制台，按 a 添加多条转发配置，enter/e 编辑，空格启停，d 删除。
     运行日志写入缓存目录 mtlsproxy/mtlsproxy.log，不打印到界面。
-ui 启动网页控制台，可添加多条转发配置，分别编辑、启动、停止和删除。
-listen 默认 HTTP 反向代理：浏览器访问监听地址即可打开目标页面。
-tcp 为字节流隧道，适用于 gRPC / 裸 TCP；客户端连明文端口，工具用证书做 mTLS。
HTTP 模式 /__mtls/check 只探测握手，/__mtls/health 返回 ok。
`, `Usage:
  mtlsproxy -tui
  mtlsproxy -ui 127.0.0.1:9000
  mtlsproxy -target https://host:port -cert client.crt -key client.key -ca ca.crt
  mtlsproxy -listen 127.0.0.1:8000 -target https://host:port -cert client.crt -key client.key -ca ca.crt
  mtlsproxy -tcp -listen 127.0.0.1:8000 -target host:50051 -alpn h2 -cert client.crt -key client.key -ca ca.crt
  mtlsproxy -inspect -cert client.crt -key client.key -ca ca.crt

-tui starts a terminal console: press a to add forwards, enter/e to edit, space to start/stop, d to delete.
     Run logs go to the cache dir mtlsproxy/mtlsproxy.log, never printed to the screen.
-ui starts a web console: add, edit, start, stop and delete forwards.
-listen is an HTTP reverse proxy by default: open the listen address in a browser to reach the target.
-tcp is a byte-stream tunnel for gRPC / raw TCP: clients connect in plaintext, the tool does mTLS with the cert.
HTTP mode: /__mtls/check probes the handshake, /__mtls/health returns ok.
`))
	flag.PrintDefaults()
	os.Exit(2)
}
