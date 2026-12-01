// Package webui 提供零构建 Web UI 的公共基础设施：
// 官方 Vue 3 浏览器 ESM 构建、极简 shadcn 风格设计系统 CSS，
// 以及各工具复用的前端文件服务与 JSON 接口辅助函数。
//
// 约定：各工具的前端代码只使用原生 ESM + importmap，不引入 npm 与构建链路，
// 所有依赖离线 vendor 并通过 embed 打进二进制，保证 go install 后开箱即用。
// 各工具的 index.html 直接引用 Prefix 下的固定路径，例如：
//
//	<link rel="stylesheet" href="/webui/assets/ui.css">
//	<script type="importmap">{ "imports": { "vue": "/webui/vendor/vue.esm-browser.prod.js" } }</script>
//
// 一个带 UI 的工具通常只需要三行注册：
//
//	mux.Handle("/", webui.Static(webui.FS(staticFS, dev)))
//	mux.Handle(webui.Prefix, webui.Handler())
//	mux.Handle("POST /api", webui.JSON(api))
package webui

import (
	"embed"
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"net/http"
	"os"
)

// Prefix 是公共静态资源（vendor 与设计系统）的统一 URL 前缀。
const Prefix = "/webui/"

//go:embed vendor assets
var static embed.FS

// Handler 返回服务于 Prefix 的 http.Handler，提供公共静态资源，调用方需自行注册到 Prefix 路径：
//
//	mux.Handle(webui.Prefix, webui.Handler())
func Handler() http.Handler {
	return http.StripPrefix(Prefix, http.FileServerFS(static))
}

// FS 返回工具的前端文件系统，约定前端放在工具的 static/ 目录下：
// dev 为 true 时直接读取磁盘上的 static/（需在工具目录下运行，修改后刷新即生效），
// 否则使用通过 //go:embed static 嵌入二进制的 embedded。
func FS(embedded embed.FS, dev bool) fs.FS {
	if dev {
		fmt.Println("Dev mode: serving frontend from ./static on disk")
		return os.DirFS("static")
	}

	frontend, err := fs.Sub(embedded, "static")
	if err != nil {
		// //go:embed static 保证了子目录一定存在，走到这里说明调用方传错了
		panic("webui: " + err.Error())
	}
	return frontend
}

// Static 返回服务工具前端文件的 http.Handler，注册在根路径：
// "/" 返回 index.html，"/static/" 提供其余文件。
//
//	mux.Handle("/", webui.Static(frontend))
func Static(frontend fs.FS) http.Handler {
	files := http.StripPrefix("/static/", http.FileServerFS(frontend))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			files.ServeHTTP(w, r)
			return
		}

		// 每次请求都读取，保证 dev 模式下 index.html 的修改同样刷新即生效
		index, err := fs.ReadFile(frontend, "index.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write(index)
	})
}

// JSON 把「处理请求 → 返回结果或错误」的函数适配为 http.Handler：
// 结果序列化为 JSON 并返回 200，返回错误时输出 500 与错误信息。
//
//	mux.Handle("POST /api", webui.JSON(api)) // api: func(*http.Request) (T, error)
func JSON[T any](handler func(*http.Request) (T, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result, err := handler(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		content, err := json.Marshal(result)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(content)
	})
}
