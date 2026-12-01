package main

import (
	"bytes"
	"embed"
	"encoding/json/v2"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"net/http"
	"os"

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

	// frontend fs：以 static/ 为根，开发模式下改为直接读磁盘
	var frontend = os.DirFS("static")
	if !dev {
		var err error
		frontend, err = fs.Sub(staticFS, "static")
		if err != nil {
			log.Fatal(err)
		}
	} else {
		fmt.Println("Dev mode: serving frontend from ./static on disk")
	}

	// start server
	mux := http.NewServeMux()
	mux.Handle("/", staticHandler(frontend))
	mux.Handle(webui.Prefix, webui.Handler())
	mux.HandleFunc("/api", wrapHandler(apiHandler))
	err := http.ListenAndServe(addr, mux)
	if err != nil {
		log.Fatal(err)
	}
}

func wrapHandler(handler func(*http.Request) ([]byte, error)) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		log.Printf("%s %s\n", request.Method, request.URL.String())
		content, err := handler(request)
		if err != nil {
			writer.WriteHeader(500)
			_, _ = writer.Write([]byte("Server Error: " + err.Error()))
		} else {
			writer.WriteHeader(200)
			_, _ = writer.Write(content)
		}
	}
}

func apiHandler(request *http.Request) (content []byte, err error) {
	err = request.ParseForm()
	if err != nil {
		return
	}

	input := request.FormValue("input")
	raw := request.FormValue("raw") == "true"

	output, parseErr := parseCode(input, raw)
	var parseErrStr string
	if parseErr != nil {
		parseErrStr = parseErr.Error()
	}

	content, err = json.Marshal(struct {
		Code   string
		Input  string
		Output string
		Error  string
	}{
		"api",
		input,
		output,
		parseErrStr,
	})

	return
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

// staticHandler 服务前端静态文件：根路径返回 index.html，其余按 /static/ 前缀查找。
func staticHandler(frontend fs.FS) http.HandlerFunc {
	fileServer := http.StripPrefix("/static/", http.FileServerFS(frontend))
	index, err := fs.ReadFile(frontend, "index.html")
	if err != nil {
		panic("go-ast-ui: " + err.Error())
	}

	return func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/" {
			fileServer.ServeHTTP(writer, request)
			return
		}

		writer.Header().Set("Content-Type", "text/html")
		writer.WriteHeader(200)
		_, _ = writer.Write(index)
	}
}
