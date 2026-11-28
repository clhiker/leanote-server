#!/bin/bash
# Leanote 启动脚本
# 用法:
#   ./sh/run.sh            # 前台运行(默认 dev 模式, 端口读 conf/app.conf)
#   ./sh/run.sh prod       # 生产模式
#   ./sh/run.sh prod 9000  # 生产模式 + 指定端口
#
# 前置: 先执行 ./sh/build.sh 生成 bin/leanote; MongoDB 已启动 (8.0)
set -e

SCRIPTPATH=$(cd "$(dirname "$0")/.."; pwd)
cd "$SCRIPTPATH"

RUN_MODE="${1:-dev}"
PORT="${2:-}"

if [ ! -x "./bin/leanote" ]; then
  echo "[run] 未找到 ./bin/leanote, 请先运行 ./sh/build.sh"
  exit 1
fi

# 二进制通过 srcPath + importPath 定位 conf/public/views,
# 这里用当前项目根作为 srcPath 的父目录构造 <srcPath>/<importPath> 结构。
# 采用 GOPATH 式软链, 兼容 revel 的路径解析。
IMPORT_PATH="github.com/leanote/leanote"
GOPATH_SRC="$SCRIPTPATH/.gorun/src"
LINK="$GOPATH_SRC/$IMPORT_PATH"
mkdir -p "$(dirname "$LINK")"
# 让 <src>/github.com/leanote/leanote 指向项目根
if [ ! -e "$LINK" ]; then
  ln -s "$SCRIPTPATH" "$LINK"
fi

echo "[run] 模式=$RUN_MODE 端口=${PORT:-配置文件默认} srcPath=$GOPATH_SRC"
ARGS="-runMode=$RUN_MODE -importPath=$IMPORT_PATH -srcPath=$GOPATH_SRC"
if [ -n "$PORT" ]; then
  ARGS="$ARGS -port=$PORT"
fi

exec "./bin/leanote" $ARGS
