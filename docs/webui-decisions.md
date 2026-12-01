# Web UI 工具选型与演进备忘

记录围绕 `xtools` 中带 Web UI 的 CLI 工具所做的技术选型与暂缓决策，供后续新增工具时参考。

## 1. 前端技术栈：零构建 Vue 3 + 极简原生 CSS

- **结论**：不引入 npm 工程与构建链路，使用 Vue 3 官方浏览器 ESM 构建（`vue.esm-browser.prod.js`）+ `<script type="importmap">` + 极简 shadcn 风格原生 CSS（`internal/webui/assets/ui.css`）+ 原生 `fetch` / `AbortController`。
- **原因**：
  - 仓库目标是靠 `go install` 分发单二进制，`//go:embed` 直接打包源码比维护 `node_modules` / 构建产物更轻、离线可用。
  - 拒绝 htmx：保持前后端边界清晰，后端只吐 JSON API 和静态文件，渲染与状态全归前端。
  - 排除 Preact + HTM：HTM 与 JSX 的细微差异（`<${Comp} />`、`onInput` 等）在 AI 生成和人工 review 时存在持续摩擦。
  - 排除 Alpine.js：缺少递归组件能力，面对 AST 树这类潜在的复杂视图上限不够。
  - 排除 `petite-vue`：长期停更；官方 Vue 3 Browser ESM 是一等公民，AI 生成稳定且支持复杂组件。

## 2. HTTP 框架：标准库 `net/http` + `internal/webui`，不引入 Gin

- **结论**：继续使用标准库 `net/http`（Go 1.27 `ServeMux` 已支持方法与通配符路由），将通用逻辑上提到 `internal/webui`（目前提供 `Handler` / `FS` / `Static` / `JSON`）。
- **原因**：
  - 引入 Gin 实测会给单工具二进制增加约 12.9 MB（从 8.4 MB 增至 21.3 MB）并拉入 55 个间接模块，而代码量并不比 `internal/webui` 更精简。
  - 基于标准 `http.Handler` 的封装零依赖，即使未来其他项目使用 Gin 也能直接挂载复用。

## 3. CLI 参数框架与启动脚手架：暂不引入 Cobra，暂不合并 `NewCommand`

- **结论**：当前暂不引入 `github.com/spf13/cobra`，也不做把 CLI 参数 + HTTP 启动打包在一起的 `webui.NewCommand` 合并封装；先保持工具各自用标准库 `flag` + 调用 `internal/webui` 细粒度辅助函数。
- **原因与触发条件**：
  - 目前仓库里只有 `go-ast-ui` 一个工具，过早抽象容易过度设计；对两个参数的单命令工具，Cobra 不会减少代码量。
  - **何时重评**：当仓库里出现**多个**带 Web UI（或有子命令需求）的 CLI 工具、共性模式稳定后再评估：
    1. 是否统一引入 Cobra（实测代价较小：约 +1.2 MB、3 个小依赖，可换来统一的 `-h/--help`、参数错误提示、子命令与补全能力）。
    2. 是否将 `-p` / `-dev` / 端口监听 / 启动日志进一步提炼为 `internal/webui` 的统一命令构造器。

## 4. 端口分配策略

- **显式指定 `-p {port}`**：写死必须绑定该端口；若端口已被占用直接报错退出，不做静默顺延，保证指定端口的行为符合预期。
- **未指定 `-p`**：从默认起始端口常量（`6600`）起依次扫描（6600、6601、6602……，设合理尝试上限如 100），绑定到第一个可用端口并输出实际访问地址。
- **实现要点**：采用 bind-and-keep，直接复用 `net.Listen` 返回的 `net.Listener` 交给 `http.Serve`，不要探测后关闭再重新监听，避免端口竞态。
