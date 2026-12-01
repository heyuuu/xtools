// go-ast-ui 在浏览器里解析 Go 源码，实时展示精简（pretty）或原始（ast.Fprint）的 AST。
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
)

const (
	defaultHost    = "localhost"
	defaultPort    = 6600
	maxPortScanTry = 100
)

func main() {
	// parse args
	var port int
	flag.IntVar(&port, "p", 0, fmt.Sprintf("监听端口（未指定时从 %d 起自动扫描可用端口）", defaultPort))
	flag.Parse()

	// listen
	portSpecified := port != 0
	ln, boundPort, err := listen(defaultHost, port, portSpecified)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = ln.Close() }()

	fmt.Printf("Web UI Url:  http://%s:%d/\n\n", defaultHost, boundPort)

	// start server
	if err := http.Serve(ln, router()); err != nil {
		log.Fatal(err)
	}
}

func listen(host string, port int, explicit bool) (net.Listener, int, error) {
	if explicit {
		if port < 1 || port > 65535 {
			return nil, 0, fmt.Errorf("invalid port %d: must be between 1 and 65535", port)
		}
		ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", host, port))
		if err != nil {
			return nil, 0, err
		}
		return ln, port, nil
	}
	return listenFrom(host, defaultPort, maxPortScanTry)
}

func listenFrom(host string, startPort, maxTries int) (net.Listener, int, error) {
	var lastErr error
	for p := startPort; p < startPort+maxTries && p <= 65535; p++ {
		ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", host, p))
		if err == nil {
			return ln, p, nil
		}
		lastErr = err
	}
	return nil, 0, fmt.Errorf("no available port found starting from %d (tried %d): %w", startPort, maxTries, lastErr)
}
