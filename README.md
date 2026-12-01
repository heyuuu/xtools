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

## 使用方式

在本仓库目录下直接运行或安装对应工具，例如：

```bash
go run ./cmd/go-ast-ui
go install ./cmd/go-ast-ui
```
