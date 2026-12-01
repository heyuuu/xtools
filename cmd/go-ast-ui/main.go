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
	"net/http"

	"xtools/cmd/go-ast-ui/pretty"
	"xtools/internal/webui"
)

var (
	//go:embed static
	staticFS embed.FS
)

func main() {
	// parse args
	var port int
	var dev bool
	flag.IntVar(&port, "p", 8082, "port")
	flag.BoolVar(&dev, "dev", false, "开发模式：前端文件直接读磁盘，修改后刷新即生效")
	flag.Parse()

	// addr
	addr := fmt.Sprintf("localhost:%d", port)
	fmt.Printf("Web UI Url:  http://%s/\n\n", addr)

	// start server
	mux := http.NewServeMux()
	mux.Handle("/", webui.Static(webui.FS(staticFS, dev)))
	mux.Handle(webui.Prefix, webui.Handler())
	mux.Handle("POST /api", webui.JSON(api))
	err := http.ListenAndServe(addr, mux)
	if err != nil {
		log.Fatal(err)
	}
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
