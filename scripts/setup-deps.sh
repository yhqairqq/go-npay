#!/usr/bin/env bash
# 使用国内镜像下载依赖并更新 vendor 目录
set -euo pipefail

export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"
export GOSUMDB="${GOSUMDB:-sum.golang.google.cn}"

echo "GOPROXY=$GOPROXY"
go mod download
go mod vendor
echo "done"
