package main

import (
	"bytes"
	"embed"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"net"
	"net/http"

	"xtools/cmd/go-ast-ui/pretty"
	"xtools/internal/webui"
)

const (
	defaultHost    = "localhost"
	defaultPort    = 6600
	maxPortScanTry = 100
)

var (
	//go:embed static
	staticFS embed.FS
)

func main() {
	// parse args
	var port int
	var dev bool
	flag.IntVar(&port, "p", 0, fmt.Sprintf("监听端口（未指定时从 %d 起自动扫描可用端口）", defaultPort))
	flag.BoolVar(&dev, "dev", false, "开发模式：前端文件直接读磁盘，修改后刷新即生效")
	flag.Parse()

	portSpecified := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "p" {
			portSpecified = true
		}
	})

	// listen
	ln, boundPort, err := listen(defaultHost, port, portSpecified)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = ln.Close() }()

	fmt.Printf("Web UI Url:  http://%s:%d/\n\n", defaultHost, boundPort)

	// start server
	mux := http.NewServeMux()
	mux.Handle("/", webui.Static(webui.FS(staticFS, dev)))
	mux.Handle(webui.Prefix, webui.Handler())
	mux.Handle("POST /api", webui.JSON(api))
	if err := http.Serve(ln, mux); err != nil {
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

// apiResult 是 /api 的响应；解析失败时 Error 非空，Output 为空。
type apiResult struct {
	Code   string
	Input  string
	Output string
	Error  string
}

func api(request *http.Request) (apiResult, error) {
	err := request.ParseForm()
	if err != nil {
		return apiResult{}, err
	}

	input := request.FormValue("input")
	raw := request.FormValue("raw") == "true"

	output, parseErr := parseCode(input, raw)
	result := apiResult{Code: "api", Input: input, Output: output}
	if parseErr != nil {
		result.Error = parseErr.Error()
	}
	return result, nil
}

func parseCode(code string, raw bool) (string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", []byte(code), parser.ParseComments)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if raw {
		err = ast.Fprint(&buf, nil, file, ast.NotNilFilter)
	} else {
		err = pretty.PrettyPrint(&buf, file)
	}
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}
