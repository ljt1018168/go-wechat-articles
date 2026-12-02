#!/usr/bin/env bash
# coverage-gate.sh —— 覆盖率门禁
#
# 用法: ./coverage-gate.sh <最低百分比> [包路径...]
#   ./coverage-gate.sh 80 ./...
#   ./coverage-gate.sh 90 ./internal/money
#
# 退出码: 0 = 过, 1 = 覆盖率不达标, 2 = 用法/环境错误
set -euo pipefail

THRESHOLD="${1:?用法: $0 <最低百分比> [包路径...]}"
shift
PKGS=("${@:-./...}")
[ "${PKGS[0]:-}" = "" ] && PKGS=("./...")

PROFILE="$(mktemp -t coverage.XXXXXX).out"
trap 'rm -f "$PROFILE"' EXIT

# 关键: -coverpkg 让"被别的包的测试覆盖到"也算进来, mode 用 count 方便后续看热点
go test -count=1 -covermode=count -coverpkg="${PKGS[0]}" \
  -coverprofile="$PROFILE" "${PKGS[@]}" > /dev/null

# go tool cover -func 的最后一行形如: total:  (statements)  85.7%
TOTAL="$(go tool cover -func="$PROFILE" | awk '/^total:/ {sub(/%$/, "", $NF); print $NF}')"
[ -z "$TOTAL" ] && { echo "无法从 profile 解析出覆盖率"; exit 2; }

# awk 比较, 避免 shell 只能做整数比较
PASS="$(awk -v got="$TOTAL" -v want="$THRESHOLD" 'BEGIN { print (got + 0 >= want + 0) ? "1" : "0" }')"

if [ "$PASS" = "1" ]; then
  echo "覆盖率 ${TOTAL}% >= ${THRESHOLD}%  通过"
  exit 0
fi

echo "覆盖率 ${TOTAL}% < ${THRESHOLD}%  不通过"
echo "拉低覆盖率的函数:"
go tool cover -func="$PROFILE" | awk '$NF + 0 < 60 && $1 != "total:" { print "  " $0 }'
exit 1
