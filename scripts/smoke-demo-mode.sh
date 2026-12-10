#!/usr/bin/env bash
# 演示模式冒烟：一条命令证明「开关真的生效，且拦截矩阵与规格一致」。
#
# 与 backend/middleware/demo_test.go 的分工：
#   单测   验矩阵本身（直接构造请求，不连数据库、不打端口）
#   本脚本 验「中间件真的挂上了 + 配置开关真的读到了」——单测全绿但忘了在
#          router.protected 组挂载，用户侧依然是可写状态，只有真跑一遍能发现。
#
# 流程：构建 → 临时 db + 随机端口 + BASE_BACKEND_DEMO=true 启动 → 断言 demo_mode
#       → 登录 → 逐条验证只读/拦截矩阵 → 清理。全部用环境变量开启，不依赖 config.yaml。
set -euo pipefail

if ! command -v jq >/dev/null 2>&1; then
  echo "❌ 需要 jq 解析响应（macOS: brew install jq）" >&2
  exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
BACKEND_DIR="$ROOT_DIR/backend"

TMP_DIR="$(mktemp -d /tmp/base_demo_smoke_XXXXXX)"
DB_FILE="$TMP_DIR/base.db"
BIN_FILE="$TMP_DIR/base"
SERVER_LOG="$TMP_DIR/server.log"

PORT="$((20000 + RANDOM % 20000))"
BASE_URL="http://127.0.0.1:${PORT}"
SERVER_PID=""

cleanup() {
  if [[ -n "$SERVER_PID" ]]; then
    kill "$SERVER_PID" 2>/dev/null || true
    wait "$SERVER_PID" 2>/dev/null || true
  fi
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT

echo "==> 构建后端..."
(cd "$BACKEND_DIR" && go build -o "$BIN_FILE" .)

echo "==> 以演示模式启动（端口 ${PORT}，临时 db，BASE_BACKEND_DEMO=true）..."
BASE_BACKEND_SERVER_PORT="$PORT" \
BASE_BACKEND_DB_DSN="$DB_FILE" \
BASE_BACKEND_GIN_MODE=release \
BASE_BACKEND_DEMO=true \
"$BIN_FILE" >"$SERVER_LOG" 2>&1 &
SERVER_PID=$!

ready=0
for _ in $(seq 1 40); do
  if curl -sf "$BASE_URL/api/system/info" >/dev/null 2>&1; then
    ready=1
    break
  fi
  sleep 0.5
done
if [[ "$ready" != "1" ]]; then
  echo "❌ 服务启动超时" >&2
  cat "$SERVER_LOG" >&2
  exit 1
fi

if ! grep -q "演示模式已开启" "$SERVER_LOG"; then
  echo "❌ 启动日志未出现「演示模式已开启」，开关可能没读到" >&2
  cat "$SERVER_LOG" >&2
  exit 1
fi

echo "==> 断言 /api/system/info 暴露 demo_mode=true ..."
DEMO_FLAG="$(curl -s "$BASE_URL/api/system/info" | jq -r '.data.demo_mode')"
if [[ "$DEMO_FLAG" != "true" ]]; then
  echo "❌ demo_mode 期望 true，实际 ${DEMO_FLAG}" >&2
  exit 1
fi

echo "==> 登录 admin ..."
LOGIN_RESP="$(curl -s -X POST "$BASE_URL/api/auth/login" \
  -H 'Content-Type: application/json' -d '{"username":"admin","password":"admin123"}')"
TOKEN="$(printf '%s' "$LOGIN_RESP" | jq -r '.data.token // empty')"
if [[ -z "$TOKEN" ]]; then
  echo "❌ 登录失败：" >&2
  echo "$LOGIN_RESP" >&2
  exit 1
fi

# api <http-status 期望> <method> <path> [body] [desc]
# 断开点用 HTTP 状态码：演示拦截是 423，权限失败是 403，正常是 200，三者不会混。
expect_status() {
  local want="$1" method="$2" path="$3" body="${4:-}" desc="$5" got resp
  if [[ -n "$body" ]]; then
    resp="$(curl -s -o "$TMP_DIR/resp.json" -w '%{http_code}' -X "$method" "$BASE_URL$path" \
      -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "$body")"
  else
    resp="$(curl -s -o "$TMP_DIR/resp.json" -w '%{http_code}' -X "$method" "$BASE_URL$path" \
      -H "Authorization: Bearer $TOKEN")"
  fi
  got="$resp"
  if [[ "$got" != "$want" ]]; then
    echo "❌ ${desc}：期望 HTTP ${want}，实际 ${got}" >&2
    cat "$TMP_DIR/resp.json" >&2
    exit 1
  fi
}

echo "==> 1/6 只读放行：GET /api/users ..."
expect_status 200 GET "/api/users?page=1&page_size=10" "" "系统管理查询"

echo "==> 2/6 系统管理只读：用户增/改/删全部 423 ..."
expect_status 423 POST "/api/users" '{"username":"demo_probe","password":"123456"}' "演示模式新增用户"
expect_status 423 PUT "/api/users/1" '{"real_name":"x"}' "演示模式修改用户"
expect_status 423 DELETE "/api/users/1" "" "演示模式删除用户"
if ! grep -q "演示模式" "$TMP_DIR/resp.json"; then
  echo "❌ 拦截消息未含「演示模式」：" >&2
  cat "$TMP_DIR/resp.json" >&2
  exit 1
fi

echo "==> 3/6 字典可增不可删 ..."
expect_status 200 POST "/api/dict/types" '{"name":"演示字典","code":"demo_smoke_type","status":1}' "演示模式新增字典类型"
DICT_ID="$(jq -r '.data.id // empty' "$TMP_DIR/resp.json")"
if [[ -z "$DICT_ID" ]]; then
  echo "❌ 未能取到新建字典类型 id" >&2
  cat "$TMP_DIR/resp.json" >&2
  exit 1
fi
expect_status 423 PUT "/api/dict/types/${DICT_ID}" '{"name":"改不了","code":"demo_smoke_type"}' "演示模式修改字典类型"
expect_status 423 DELETE "/api/dict/types/${DICT_ID}" "" "演示模式删除字典类型"

# 业务模块「可增改、只拦删除」这一分支由 middleware/demo_test.go 的通配路由用例覆盖：
# 本基座当前没有真实业务模块，脚本里造一个不存在的 /api/orders 只会得到 404（路由未匹配
# 时 group 中间件不执行），那样的断言是假证据。

echo "==> 4/6 密码不可修改（admin 也不行）..."
expect_status 423 PUT "/api/auth/password" '{"old_password":"admin123","new_password":"hacked123"}' "演示模式修改密码"

echo "==> 5/6 退出登录必须可用 ..."
expect_status 200 POST "/api/auth/logout" "" "演示模式退出登录"

echo "==> 6/6 用旧 token 再验一次（退出后 token 失效属于正常，这里只验拦截先于业务）..."
LATE="$(curl -s -o /dev/null -w '%{http_code}' -X DELETE "$BASE_URL/api/roles/1" -H "Authorization: Bearer $TOKEN")"
if [[ "$LATE" != "423" && "$LATE" != "401" ]]; then
  echo "❌ 旧 token 删除角色期望 423 或 401，实际 ${LATE}" >&2
  exit 1
fi

echo "✅ 演示模式冒烟通过：demo_mode 标识、系统管理只读、字典可增不可删、密码禁改、登出可用"
