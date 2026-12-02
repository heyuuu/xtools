# xtools

Go 实验性 CLI 工具仓库，作为各类小工具的快速迭代孵化目录。

定位类似于 [x](https://github.com/heyuuu/x)，区别在于 `x` 收纳实验性库包，而 `xtools` 收纳 CLI 工具。工具在快速验证和迭代阶段先放在这里，一旦足够成熟，就应该离开本仓库，成为独立项目。

## 工具列表

| 目录 | 工具 | 说明 |
| --- | --- | --- |
| `cmd/go-ast-ui` | `go-ast-ui` | Go AST 可视化 Web UI，解析 Go 代码并展示格式化或原始 AST |

## 目录结构

- `cmd/{name}`：各个 CLI 工具，每个目录对应一个独立的可执行程序。
- `internal/`：内部公共代码目录，供仓库内各工具复用。
- `internal/webui`：Web UI 公共基础设施，见下文。
- `scripts/`：辅助脚本，如下载 vendored 前端依赖的 `update-webui-vendor.sh`。

## Web UI 用法与约定

带 Web UI 的工具采用**零构建**前端方案：没有 npm 工程和构建步骤，源码即交付物；依赖离线 vendor 并通过 `embed` 打进二进制，`go install` 后开箱即用。

### 技术栈

- **框架**：Vue 3 官方浏览器 ESM 构建（`internal/webui/vendor`），通过 `<script type="importmap">` 引入，页面代码使用原生 ESM。
- **样式**：`internal/webui/assets/ui.css`，极简的 shadcn 风格设计系统（CSS 变量 + 原生 CSS），自动跟随系统亮/暗色。
- **后端**：gin 路由 + go-playground/validator 参数校验；静态文件只服务工具 `public/` 与 `internal/webui/` 两个目录，其余路径需显式注册 handler，未匹配一律 404。
- **HTTP**：原生 `fetch` + `AbortController`，不引入请求库。

### 约定

1. **不引入 npm 工程与构建步骤**：没有 `package.json`、`node_modules` 和打包器，不使用 JSX / TS / SFC 等需要编译的语法；npm 只在更新 vendor 时使用。
2. **不引用 CDN 或任何外链资源**：第三方库一律用 `just update-vendor` 下载到 `internal/webui/vendor`（版本固定在 `scripts/update-webui-vendor.sh`），再通过 importmap 引入，保证离线可用。
3. **后端只提供 JSON API 和静态文件**：不在 Go 里拼接 HTML，状态与渲染全部由前端完成。
4. **样式只用设计系统的组件类和 CSS 变量**：不引入其他 CSS 框架，不写死颜色，统一用 `--background`、`--foreground`、`--border`、`--radius`、`--font-mono` 等变量；页面特有样式写在页面自己的 `<style>` 中。
5. **交互优先使用浏览器原生能力**：如 `<dialog>`、`<details>`、Popover API，不引入组件库；图标需要时直接内联 SVG。
6. **文件职责固定**：模板写在 `index.html` 的 `<template>` 中而非 JS 字符串；`app.js` 负责状态与渲染；所有后端请求收口在 `api.js`。

### 新增带 UI 的工具

以 `cmd/go-ast-ui` 为参考实现，前端文件放在 `cmd/{name}/public/`：

```text
public/
├── index.html        # 页面结构、<template> 模板、页面样式
└── static/
    ├── app.js        # Vue 应用：状态与渲染
    └── api.js        # 后端请求的唯一出口
```

1. `index.html` 的 `<head>` 引入设计系统与 importmap，之后即可 `import { createApp } from "vue"`：

   ```html
   <link rel="stylesheet" href="/webui/assets/ui.css">
   <script type="importmap">
   { "imports": { "vue": "/webui/vendor/vue.esm-browser.prod.js" } }
   </script>
   ```

2. Go 侧用 `//go:embed public` 嵌入前端，路由分三类：`/webui/` 服务公共资源；`/api/*` 注册接口（`apiHandler` 把 `func(输入) (*输出, error)` 适配为 JSON 接口，参数以 `binding` tag 声明校验规则，校验失败返回 400，成功与业务失败统一返回 `{ok, message, data}` 信封）；其余未匹配路由的请求在 `public/` 下按同路径查找静态文件（`/` 自动返回 `public/index.html`），找到即返回、找不到 404。因此 `public/` 下可任意新增子目录，只有 `/api` 前缀保留给接口：

   ```go
   //go:embed public
   var publicFS embed.FS

   r := gin.New()
   r.Use(gin.Recovery())
   r.StaticFS(webui.Prefix, http.FS(webui.FS)) // /webui/* 公共资源
   r.NoRoute(func(c *gin.Context) {            // 其余路径 → public/ 下同路径文件
       if p := c.Request.URL.Path; p == "/api" || strings.HasPrefix(p, "/api/") {
           http.NotFound(c.Writer, c.Request) // /api 保留给接口
           return
       }
       http.FileServer(http.FS(publicFS)).ServeHTTP(c.Writer, c.Request)
   })
   r.POST("/api/parse", apiHandler(handleParse)) // handleParse: func(ParseInput) (*ParseOutput, error)
   ```

3. 运行 `just run {name}`，打开控制台打印的地址（未指定 `-p` 时从 6600 起自动扫描可用端口）；前端文件打进二进制，改动后需重新运行。

需要新的第三方库时：在 `scripts/update-webui-vendor.sh` 末尾的依赖清单里追加一行 `fetch`，执行 `just update-vendor` 并提交产物，再在 `index.html` 的 importmap 中增加映射。

## 使用方式

在本仓库目录下直接运行或安装对应工具，例如：

```bash
go run ./cmd/go-ast-ui
go install ./cmd/go-ast-ui
```
