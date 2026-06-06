#!/usr/bin/env bash
# 修复 GoLand 无法下载依赖（proxy.golang.org 超时）
set -euo pipefail

GO_ENV_FILE="${HOME}/Library/Application Support/go/env"
mkdir -p "$(dirname "${GO_ENV_FILE}")"

cat > "${GO_ENV_FILE}" <<'EOF'
GOPROXY=https://goproxy.cn,direct
GOSUMDB=sum.golang.google.cn
EOF

echo "已写入 ${GO_ENV_FILE}:"
cat "${GO_ENV_FILE}"

export GOPROXY=https://goproxy.cn,direct
export GOSUMDB=sum.golang.google.cn

cd "$(dirname "$0")/.."
go mod download
go mod vendor

echo ""
echo "完成。请重启 GoLand，然后右键 go.mod → Sync dependencies。"
