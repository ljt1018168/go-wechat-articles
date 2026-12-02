#!/usr/bin/env bash
# lint-gate.sh —— 只拦「本次改动新引入」的 lint 问题
#
# 用法：
#   tools/lint-gate.sh                 # 与 HEAD~1 比
#   tools/lint-gate.sh origin/main     # 与主干比（CI 里用这个）
#
# 退出码：0 = 干净；1 = 新代码引入了问题；2 = 环境/参数问题
set -uo pipefail

BASE="${1:-HEAD~1}"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

command -v golangci-lint >/dev/null || { echo "golangci-lint 不在 PATH 里"; exit 2; }

# 1) 算出「本次新增/修改」的行号集合：file:line
#    - git diff 覆盖已跟踪文件的改动
#    - 未跟踪的新文件不在 diff 里，单独算（整个文件都算新增）
{
  git diff --unified=0 --no-color "$BASE" -- '*.go' \
    | awk '
        /^\+\+\+ /{ f=$2; sub(/^b\//,"",f); next }
        /^@@ /{
          split($3, a, ",")
          start = substr(a[1], 2) + 0
          len   = (a[2] == "") ? 1 : a[2] + 0
          for (i = 0; i < len; i++) print f ":" (start + i)
        }
      '
  git ls-files --others --exclude-standard -- '*.go' \
    | while IFS= read -r f; do
        n=$(wc -l < "$f")
        [ "$n" -gt 0 ] && awk -v f="$f" 'END{for(i=1;i<=NR;i++) print f ":" i}' "$f"
      done
} | sort -u > "$WORK/touched.txt"

if [ ! -s "$WORK/touched.txt" ]; then
  echo "gate: 本次没有 .go 改动，跳过。"
  exit 0
fi

# 2) 全量跑一遍，拿到每一行的原始问题（关掉三个静默截断开关）
golangci-lint run \
  --color=never \
  --show-stats=false \
  --issues-exit-code=0 \
  --max-issues-per-linter=0 \
  --max-same-issues=0 \
  --uniq-by-line=false \
  --output.text.print-issued-lines=false \
  --output.text.print-linter-name=true \
  > "$WORK/report.txt" 2>&1 || true

# 3) 只留命中「被改动行」的问题
awk '
  NR==FNR { touched[$0] = 1; next }
  match($0, /^[^:]+:[0-9]+:[0-9]+: /) {
    split($0, p, ":")
    key = p[1] ":" p[2]
    if (touched[key]) print
  }
' "$WORK/touched.txt" "$WORK/report.txt" > "$WORK/blocking.txt"

total=$(grep -c . "$WORK/report.txt" || true)
hit=$(grep -c . "$WORK/blocking.txt" || true)

if [ "$hit" -gt 0 ]; then
  echo "gate: 本次改动引入了 $hit 个问题（全仓共 $total 个，存量不拦）"
  echo "---"
  cat "$WORK/blocking.txt"
  exit 1
fi

echo "gate: 本次改动干净（全仓仍有 $total 个存量问题，按计划慢慢清）"
exit 0
