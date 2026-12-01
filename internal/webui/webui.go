// Package webui 提供零构建 Web UI 的公共基础设施：
// 官方 Vue 3 浏览器 ESM 构建、极简 shadcn 风格设计系统 CSS，
// 以及各工具复用的 gin 静态路由注册。
//
// 约定：各工具的前端代码只使用原生 ESM + importmap，不引入 npm 与构建链路，
// 所有依赖离线 vendor 并通过 embed 打进二进制，保证 go install 后开箱即用。
// 各工具的 index.html 直接引用 Prefix 下的固定路径，例如：
//
//	<link rel="stylesheet" href="/webui/assets/ui.css">
//	<script type="importmap">{ "imports": { "vue": "/webui/vendor/vue.esm-browser.prod.js" } }</script>
//
// 一个带 UI 的工具的注册通常只需要两行：
//
//	webui.Register(r, publicFS)                   // 静态路由：/webui/* 公共资源，/ 与 /static/* 本工具前端
//	r.POST("/api/parse", apiHandler(handleParse)) // JSON 接口：func(输入) (*输出, error)
package webui

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Prefix 是公共静态资源（vendor 与设计系统）的统一 URL 前缀。
const Prefix = "/webui"

// FS 是公共静态资源（vendor 与设计系统）的嵌入文件系统，由 Register 服务于 Prefix 下。
//
//go:embed vendor assets
var FS embed.FS

// Register 在 gin 路由上注册带 UI 工具的全部静态路由：
// Prefix 下提供公共 vendor 与设计系统，"/" 返回前端 index.html，"/static/" 提供前端其余文件。
// frontend 需以 //go:embed public 嵌入工具的 public/ 目录（index.html 与 static/ 子目录）；
// 之外的路径不注册任何 handler，由调用方的其他路由或 gin 的 404 兜底。
func Register(router gin.IRoutes, frontend embed.FS) {
	router.StaticFS(Prefix, http.FS(FS))

	files, err := fs.Sub(frontend, "public/static")
	if err != nil {
		// //go:embed public 保证了子目录一定存在，走到这里说明调用方传错了
		panic("webui: " + err.Error())
	}
	router.StaticFS("/static", http.FS(files))

	// 不用 StaticFileFS：http.FileServer 会把以 /index.html 结尾的路径 301 到 ./
	index, err := fs.ReadFile(frontend, "public/index.html")
	if err != nil {
		panic("webui: " + err.Error())
	}
	router.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", index)
	})
}
