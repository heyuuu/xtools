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

## Web UI 约定

带 Web UI 的工具采用**零构建**前端方案，不引入 npm 与构建链路，所有依赖离线 vendor 并通过 `embed` 打进二进制，`go install` 后开箱即用：

- **框架**：Vue 3 官方浏览器 ESM 构建（`internal/webui/vendor`），通过 `<script type="importmap">` 引入，页面代码使用原生 ESM，无需打包。
- **样式**：`internal/webui/assets/ui.css`，一份极简的 shadcn 风格设计系统（CSS 变量 + 原生 CSS），自动跟随系统亮/暗色。
- **结构**：各工具的前端放在 `cmd/{name}/static/`，后端只提供 JSON API，不拼接 HTML。
- **开发**：工具支持 `-dev` 参数时，前端文件直接读磁盘，修改后刷新浏览器即生效，无需重新编译。

新增带 UI 的工具时，在 `mux` 上注册 `webui.Handler()` 到 `webui.Prefix`，并在 `index.html` 中引用 `/webui/` 下的固定路径即可复用整套基础设施。

## 使用方式

在本仓库目录下直接运行或安装对应工具，例如：

```bash
go run ./cmd/go-ast-ui
go install ./cmd/go-ast-ui
```
