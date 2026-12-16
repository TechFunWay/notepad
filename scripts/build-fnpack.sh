#!/bin/bash
# ---- 飞牛打包签名（统一口径，源自父仓库 fnos-signing/README.md）----
# 有开发者证书 -> 签名打包；无证书 -> --nosign 打调试包(不能上架)；旧版 fnpack 无 cert 子命令 -> 原样构建。
fnpack_build() {
  if ! fnpack cert --help >/dev/null 2>&1; then
    fnpack build
    return
  fi
  if fnpack cert status 2>&1 | grep -qi 'not configured'; then
    echo "⚠️  本机未导入飞牛开发者证书，改用 --nosign 打调试包（此包不能提交上架）" >&2
    fnpack build --nosign
  else
    fnpack build
  fi
}


set -euo pipefail

PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_DIR"

VERSION=$(tr -d '\n' < VERSION)
[ -z "$VERSION" ] && echo "❌ 无法获取版本号" && exit 1
BUILD_TIME=$(date -u '+%Y-%m-%dT%H:%M:%SZ')
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS="-s -w -X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME} -X main.GitCommit=${GIT_COMMIT}"
GOCACHE_DIR="${GOCACHE:-/tmp/notepad-fnos-go-cache}"
APP_NAME="techfunway-notepad"
RELEASE_DIR="release/v${VERSION}"
WORK_DIR=$(mktemp -d "${TMPDIR:-/tmp}/notepad-fnpack.XXXXXX")
trap 'rm -rf "$WORK_DIR"' EXIT

command -v fnpack >/dev/null 2>&1 || { echo "❌ 未找到 fnpack"; exit 1; }
mkdir -p "$RELEASE_DIR"

echo "============================================"
echo "  仅构建飞牛 fnOS 安装包 v${VERSION}"
echo "============================================"

echo "📦 构建飞牛前端..."
VITE_FNOS_APP=false VITE_BASE_PATH="/" npm --prefix web run build
cp -R web/dist "${WORK_DIR}/direct-web"
VITE_FNOS_APP=true VITE_BASE_PATH="/app/${APP_NAME}/" npm --prefix web run build
cp -R web/dist "${WORK_DIR}/gateway-web"
rm -rf server/static/dist
cp -R "${WORK_DIR}/direct-web" server/static/dist

build_fnpack() {
    local arch=$1 platform=$2 label=$3
    local binary="${WORK_DIR}/notepad-linux-${arch}"
    local package_dir="${WORK_DIR}/package-${arch}"

    echo "🔨 编译 linux/${arch}..."
    (
        cd server
        GOCACHE="$GOCACHE_DIR" CGO_ENABLED=0 GOOS=linux GOARCH="$arch" \
            go build -trimpath -ldflags="$LDFLAGS" -o "$binary" .
    )

    mkdir -p "$package_dir"
    cp -R fnpack/. "$package_dir/"
    rm -rf "$package_dir/app/server" "$package_dir/app/www"
    mkdir -p "$package_dir/app/server" "$package_dir/app/www"
    cp "$binary" "$package_dir/app/server/notepad"
    chmod +x "$package_dir/app/server/notepad"
    cp -R "${WORK_DIR}/direct-web/." "$package_dir/app/www/"
    mkdir -p "$package_dir/app/ui"
    cp -R "${WORK_DIR}/gateway-web/." "$package_dir/app/ui/"
    sed -e "s/^version.*/version               = ${VERSION#v}/" \
        -e "s/^platform.*/platform              = ${platform}/" \
        "$package_dir/manifest" > "$package_dir/manifest.tmp"
    mv "$package_dir/manifest.tmp" "$package_dir/manifest"
    find "$package_dir" -name '.DS_Store' -delete

    (cd "$package_dir" && fnpack_build)
    # 命名对齐家族规范：包名_v版本_架构.fpk（架构标 x86，不写 amd64）
    local pkg_arch="$arch"
    [ "$arch" = "amd64" ] && pkg_arch="x86"
    mv "$package_dir/${APP_NAME}.fpk" "$RELEASE_DIR/${APP_NAME}_v${VERSION#v}_${pkg_arch}.fpk"
    echo "✅ ${APP_NAME}_v${VERSION#v}_${pkg_arch}.fpk"
}

build_fnpack arm64 arm fnos-arm64
build_fnpack amd64 x86 fnos-x86

echo "✅ 飞牛安装包已输出到 ${RELEASE_DIR}/"
ls -lh "$RELEASE_DIR"/*.fpk
