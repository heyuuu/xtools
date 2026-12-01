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
	"log"
	"net/http"
	"path/filepath"

	"xtools/cmd/go-ast-ui/pretty"
)

var (
	//go:embed static
	staticFS embed.FS
)

func main() {
	// parse args
	var port int
	flag.IntVar(&port, "p", 8082, "port")
	flag.Parse()

	// addr
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	fmt.Printf("Web UI Url:  http://%s/\n\n", addr)

	// start server
	http.HandleFunc("/", staticHandler())
	http.HandleFunc("/static/", staticHandler())
	http.HandleFunc("/api", wrapHandler(apiHandler))
	err := http.ListenAndServe(addr, nil)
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

var defaultContentType = map[string]string{
	".html": "text/html",
	".js":   "text/javascript",
	".css":  "text/css",
}

func staticHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		path := request.RequestURI[1:]
		if path == "" {
			path = "static/index.html"
		}

		content, err := staticFS.ReadFile(path)
		if err != nil {
			writer.WriteHeader(404)
			_, _ = writer.Write([]byte("404 page not found"))
			return
		}

		if contentType, ok := defaultContentType[filepath.Ext(path)]; ok {
			writer.Header().Set("Content-Type", contentType)
		}

		writer.WriteHeader(200)
		_, _ = writer.Write(content)
	}
}
