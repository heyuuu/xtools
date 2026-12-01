#!/usr/bin/env bash
# 下载 internal/webui/vendor 下的全部前端依赖。
#
# 用法：./scripts/update-webui-vendor.sh 或 just update-vendor，可在任意目录下执行。
# 依赖 npm：仅更新 vendor 时需要，构建与 go install 不依赖它。
#
# 升级或新增依赖：修改文件末尾「依赖清单」，重新执行，通过 git diff 确认产物变化后提交。
set -euo pipefail

vendor_rel=internal/webui/vendor
repo_root=$(cd "$(dirname "$0")/.." && pwd)
vendor_dir="$repo_root/$vendor_rel"
mkdir -p "$vendor_dir"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# fetch <pkg@version> <包内路径>:<输出文件名>...
# 下载 → 解包 → 复制
fetch() {
    local spec=$1
    shift
    local dir
    dir=$(mktemp -d "$tmp/pkg.XXXXXX")
    echo "==> $spec"
    (cd "$dir" && npm pack "$spec" --quiet > /dev/null)
    local tgz
    tgz=$(ls "$dir"/*.tgz)
    tar -xzf "$tgz" -C "$dir"
    for pair in "$@"; do
        cp "$dir/package/${pair%%:*}" "$vendor_dir/${pair##*:}"
        echo "    -> $vendor_rel/${pair##*:}"
    done
}

# ---- 依赖清单：新增库时在此追加一行 fetch ----
fetch "vue@3.5.46" dist/vue.esm-browser.prod.js:vue.esm-browser.prod.js
