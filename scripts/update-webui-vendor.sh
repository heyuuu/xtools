#!/usr/bin/env bash
# 下载并校验 internal/webui/vendor 下的全部前端依赖。
#
# 用法：./scripts/update-webui-vendor.sh 或 just vendor，可在任意目录下执行。
# 依赖 npm 与 openssl：仅更新 vendor 时需要，构建与 go install 不依赖它们。
#
# 升级或新增依赖：修改文件末尾「依赖清单」中对应行的版本与 sha512，重新执行并提交产物。
# 查询某个版本的 sha512：npm view <pkg>@<version> dist.integrity
set -euo pipefail

vendor_rel=internal/webui/vendor
repo_root=$(cd "$(dirname "$0")/.." && pwd)
vendor_dir="$repo_root/$vendor_rel"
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
        echo "    -> $vendor_rel/${pair##*:}"
    done
}

# ---- 依赖清单：新增库时在此追加一行 fetch ----
fetch "vue@3.5.46" "sha512-0kW5CgfjMPBqmH158049SaE1muufp+K/ZyrwvSEwrwYky6QB7zL2y8kXfruneKb9O12eh0xAJL6CVSpzb9o0Kg==" \
    dist/vue.esm-browser.prod.js:vue.esm-browser.prod.js \
    LICENSE:VUE-LICENSE
