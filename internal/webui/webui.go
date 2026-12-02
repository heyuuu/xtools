// Package webui 提供零构建 Web UI 的公共基础设施：
// 官方 Vue 3 浏览器 ESM 构建、极简 shadcn 风格设计系统 CSS。
//
// 约定：各工具的前端代码只使用原生 ESM + importmap，不引入 npm 与构建链路，
// 所有依赖离线 vendor 并通过 embed 打进二进制，保证 go install 后开箱即用。
// 各工具的 index.html 直接引用 Prefix 下的固定路径，例如：
//
//	<link rel="stylesheet" href="/webui/assets/ui.css">
//	<script type="importmap">{ "imports": { "vue": "/webui/vendor/vue.esm-browser.prod.js" } }</script>
//
// 工具侧用 r.StaticFS(webui.Prefix, http.FS(webui.FS)) 把资源挂在 Prefix 下。
package webui

import (
	"embed"
)

// Prefix 是公共静态资源（vendor 与设计系统）的统一 URL 前缀。
const Prefix = "/webui"

// FS 是公共静态资源（vendor 与设计系统）的嵌入文件系统，
// 由各工具通过 r.StaticFS(webui.Prefix, http.FS(webui.FS)) 服务。
//
//go:embed vendor assets
var FS embed.FS
