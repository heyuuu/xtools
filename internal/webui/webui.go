// Package webui 提供零构建 Web UI 的公共基础设施：
// 官方 Vue 3 浏览器 ESM 构建与极简 shadcn 风格设计系统 CSS。
//
// 约定：各工具的前端代码只使用原生 ESM + importmap，不引入 npm 与构建链路，
// 所有依赖离线 vendor 并通过 embed 打进二进制，保证 go install 后开箱即用。
// 各工具的 index.html 直接引用 Prefix 下的固定路径，例如：
//
//	<link rel="stylesheet" href="/webui/assets/ui.css">
//	<script type="importmap">{ "imports": { "vue": "/webui/vendor/vue.esm-browser.prod.js" } }</script>
package webui

import (
	"embed"
	"io/fs"
	"net/http"
)

// Prefix 是公共静态资源（vendor 与设计系统）的统一 URL 前缀。
const Prefix = "/webui/"

//go:embed vendor assets
var static embed.FS

// FS 是公共静态资源的根文件系统，目录结构为 vendor/ 与 assets/。
var FS fs.FS = static

// Handler 返回服务于 Prefix 的 http.Handler，调用方需自行注册到 Prefix 路径：
//
//	mux.Handle(webui.Prefix, webui.Handler())
func Handler() http.Handler {
	return http.StripPrefix(Prefix, http.FileServerFS(FS))
}
