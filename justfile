# https://just.systems

# 列出可用命令
default:
    just --list

# 构建指定工具到 bin/ 目录
build name:
    go build -o bin/ {{ "./cmd/" + name }}

# 构建全部工具到 bin/ 目录
build-all:
    go build -o bin/ ./cmd/...

# 安装指定工具
install name:
    go install {{ "./cmd/" + name }}

# 安装全部工具
install-all:
    go install ./cmd/...

# 运行测试
test:
    go test -race ./...

# 格式化代码
fmt:
    golangci-lint fmt ./...

# 静态检查
lint:
    go vet ./...
    golangci-lint run ./...

# 自动修复 lint 问题
fix:
    golangci-lint run --fix ./...
