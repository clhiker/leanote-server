#!/bin/bash
# Leanote 构建脚本
# 用法:
#   ./sh/build.sh
#   (在任何目录执行亦可: bash /path/to/sh/build.sh)
# 产物: bin/leanote
#
# 说明:
#   - 本项目数据库驱动 go.mongodb.org/mongo-driver/v2 要求 Go >= 1.21 (go.mod 声明 1.25),
#     故必须使用 Go 1.25 编译。
#   - 若本机 Go 版本低于 1.25 或不存在, 本脚本会自动下载 Go 1.25 到 ./.gotool 使用,
#     不修改系统环境。
#   - 国内网络可先设置镜像/代理, 例如:
#       export GOPROXY=https://goproxy.cn,direct
#       export GO_DOWNLOAD_MIRROR=https://golang.google.cn/dl     # Go 安装包镜像(可选)
#       export https_proxy=http://127.0.0.1:1080                  # 走 socks/http 代理(可选)
set -e

SCRIPTPATH=$(cd "$(dirname "$0")/.."; pwd)
cd "$SCRIPTPATH"

REQUIRED_GO="1.25.14"
GO_BIN="go"

# ---- 判断是否需要下载 Go ----
need_download=0
if ! command -v go >/dev/null 2>&1; then
  echo "[build] 未找到 go, 将下载 Go ${REQUIRED_GO}"
  need_download=1
else
  CUR_VER=$(go version | awk '{print $3}' | sed 's/^go//')
  CUR_MAJ=$(echo "$CUR_VER" | cut -d. -f1)
  CUR_MIN=$(echo "$CUR_VER" | cut -d. -f2)
  CUR_MIN=${CUR_MIN:-0}
  REQ_MAJ=$(echo "$REQUIRED_GO" | cut -d. -f1)
  REQ_MIN=$(echo "$REQUIRED_GO" | cut -d. -f2)
  echo "[build] 当前 Go: $CUR_VER (需要 >= ${REQ_MAJ}.${REQ_MIN})"
  if [ "$CUR_MAJ" -lt "$REQ_MAJ" ] || { [ "$CUR_MAJ" -eq "$REQ_MAJ" ] && [ "$CUR_MIN" -lt "$REQ_MIN" ]; }; then
    echo "[build] Go 版本过低, 自动下载 Go ${REQUIRED_GO} 到 ./.gotool"
    need_download=1
  fi
fi

# ---- 下载 Go 到 ./.gotool (不污染系统) ----
if [ "$need_download" -eq 1 ]; then
  TOOL_DIR="$SCRIPTPATH/.gotool"
  GO_HOME="$TOOL_DIR/go"
  if [ ! -x "$GO_HOME/bin/go" ]; then
    mkdir -p "$TOOL_DIR"
    OS=$(uname -s | tr '[:upper:]' '[:lower:]')   # linux / darwin
    ARCH=$(uname -m)
    case "$ARCH" in
      x86_64|amd64) ARCH=amd64 ;;
      aarch64|arm64) ARCH=arm64 ;;
      *) echo "[build] 不支持的架构: $ARCH"; exit 1 ;;
    esac
    FILE="go${REQUIRED_GO}.${OS}-${ARCH}.tar.gz"
    # 可选镜像: go.dev / golang.google.cn(国内) / 阿里云
    MIRROR="${GO_DOWNLOAD_MIRROR:-https://go.dev/dl}"
    URL="$MIRROR/$FILE"
    echo "[build] 下载 $URL"
    TMPPKG="$TOOL_DIR/$FILE"
    DL_OK=0
    if command -v curl >/dev/null 2>&1; then
      curl -fL --retry 3 -o "$TMPPKG" "$URL" && DL_OK=1
    elif command -v wget >/dev/null 2>&1; then
      wget -O "$TMPPKG" "$URL" && DL_OK=1
    else
      echo "[build] 需要 curl 或 wget 才能下载 Go"; exit 1
    fi
    if [ "$DL_OK" -ne 1 ]; then
      echo "[build] Go 下载失败。可设置镜像后重试, 例如:"
      echo "         export GO_DOWNLOAD_MIRROR=https://golang.google.cn/dl"
      exit 1
    fi
    tar -C "$TOOL_DIR" -xzf "$TMPPKG"
    rm -f "$TMPPKG"
  fi
  GO_BIN="$GO_HOME/bin/go"
fi

export PATH="$(cd "$(dirname "$GO_BIN")" && pwd):$PATH"
export GOFLAGS=-mod=mod
echo "[build] 使用: $("$GO_BIN" version)"

# ---- 1. 生成 routes 与入口 (工程自带构建工具, 无需 revel 命令) ----
echo "[build] 生成 routes / app/tmp ..."
( cd app/cmd && "$GO_BIN" run . build -v ../../ ./tmptmp )
rm -rf app/cmd/tmptmp

# ---- 2. 编译二进制 ----
echo "[build] 编译 -> bin/leanote"
mkdir -p bin
"$GO_BIN" build -o bin/leanote ./app/tmp/

echo "[build] 完成: $SCRIPTPATH/bin/leanote"
ls -la bin/leanote
