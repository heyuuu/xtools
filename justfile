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

# 在工具目录下运行指定工具并透传附加参数，开发阶段测试用，如 just run go-ast-ui -dev
run name *args:
    cd {{ "./cmd/" + name }} && go run . {{ args }}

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

# vendored 前端依赖的版本与 sha512 完整性校验值，升级时同步修改：
#   npm view vue@<version> dist.integrity
# 只有更新 vendor 时才需要 npm 与 openssl，构建和 go install 不依赖它们
vue_version := "3.5.46"
vue_integrity := "sha512-0kW5CgfjMPBqmH158049SaE1muufp+K/ZyrwvSEwrwYky6QB7zL2y8kXfruneKb9O12eh0xAJL6CVSpzb9o0Kg=="

# 重新下载并校验全部 vendored 前端依赖到 internal/webui/vendor
vendor:
    #!/usr/bin/env bash
    set -euo pipefail
    vendor_dir=internal/webui/vendor
    mkdir -p "$vendor_dir"
    tmp=$(mktemp -d)
    trap 'rm -rf "$tmp"' EXIT

    # fetch <pkg@version> <sha512> <包内路径>:<输出文件名>...
    # 下载 → 校验 sha512 → 解包 → 复制，校验失败则该库不写入任何文件
    fetch() {
        local spec=$1 integrity=$2
        shift 2
        local dir
        dir=$(mktemp -d "$tmp/pkg.XXXXXX")
        echo "==> $spec"
        (cd "$dir" && npm pack "$spec" --quiet > /dev/null)
        local tgz
        tgz=$(ls "$dir"/*.tgz)
        local actual
        actual="sha512-$(openssl dgst -sha512 -binary "$tgz" | base64 | tr -d '\n')"
        if [ "$actual" != "$integrity" ]; then
            echo "sha512 校验失败: $spec" >&2
            echo "  期望: $integrity" >&2
            echo "  实际: $actual" >&2
            exit 1
        fi
        tar -xzf "$tgz" -C "$dir"
        for pair in "$@"; do
            cp "$dir/package/${pair%%:*}" "$vendor_dir/${pair##*:}"
            echo "    -> $vendor_dir/${pair##*:}"
        done
    }

    fetch "vue@{{vue_version}}" "{{vue_integrity}}" \
        dist/vue.esm-browser.prod.js:vue.esm-browser.prod.js \
        LICENSE:VUE-LICENSE
