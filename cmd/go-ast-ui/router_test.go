package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRouterStatic(t *testing.T) {
	r := router()

	get := func(target string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))
		return w
	}

	// / 与 /static/、/webui/ 分别映射到 public 与 webui 目录下的文件
	if w := get("/"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Go AST UI") {
		t.Fatalf(`GET /: code=%d body=%.200q`, w.Code, w.Body.String())
	}
	for _, target := range []string{
		"/static/app.js", "/static/api.js",
		"/webui/assets/ui.css", "/webui/vendor/vue.esm-browser.prod.js",
	} {
		if w := get(target); w.Code != http.StatusOK {
			t.Fatalf("GET %s: code=%d, want 200", target, w.Code)
		}
	}

	// 未映射到 public 或 webui 的路径一律 404
	for _, target := range []string{"/nope", "/index.html", "/static/nope.js", "/webui/nope.css"} {
		if w := get(target); w.Code != http.StatusNotFound {
			t.Fatalf("GET %s: code=%d, want 404", target, w.Code)
		}
	}
}

func TestRouterAPI(t *testing.T) {
	r := router()

	post := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/parse", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	// input 为空 → 400，提示里带上参数名
	if w := post(`{"input": ""}`); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "input") {
		t.Fatalf(`POST /api/parse {"input": ""}: code=%d body=%q`, w.Code, w.Body.String())
	}

	// 正常请求 → 200，ok=true 且 data.output 非空（raw 缺省为 false）
	w := post(`{"input": "package main"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("POST /api/parse: code=%d body=%q", w.Code, w.Body.String())
	}
	var res Envelope[ParseOutput]
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal response %q: %v", w.Body.String(), err)
	}
	if !res.Ok || res.Data == nil || res.Data.Output == "" {
		t.Fatalf("unexpected result: %+v", res)
	}

	// raw=true → 输出 ast.Fprint 的原始结构
	w = post(`{"input": "package main", "raw": true}`)
	if w.Code != http.StatusOK {
		t.Fatalf("POST /api/parse raw: code=%d body=%q", w.Code, w.Body.String())
	}
	res = Envelope[ParseOutput]{}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal response %q: %v", w.Body.String(), err)
	}
	if !res.Ok || !strings.Contains(res.Data.Output, "*ast.File") {
		t.Fatalf("raw output missing *ast.File: %+v", res)
	}

	// 语法错误是业务失败 → 200 + ok=false + message，data 为空
	w = post(`{"input": "!!!"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("POST /api/parse with invalid code: code=%d body=%q", w.Code, w.Body.String())
	}
	res = Envelope[ParseOutput]{}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal response %q: %v", w.Body.String(), err)
	}
	if res.Ok || res.Message == "" || res.Data != nil {
		t.Fatalf("unexpected result: %+v", res)
	}
}
