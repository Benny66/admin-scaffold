#!/usr/bin/env bash
# 冒烟测试：一条命令证明后端「能启动、能登录、能鉴权、能响应」。
# 流程：构建 → 随机端口 + 临时 db 启动 → 登录拿 token → 命中受保护路由 → 断言 → 清理。
# 用于 AI 每改一次后端后快速验证，把「完成了」变成可观察的事实。
set -euo pipefail

if ! command -v jq >/dev/null 2>&1; then
  echo "❌ 需要 jq 解析响应（macOS: brew install jq）" >&2
  exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

TMP_DIR="$(mktemp -d /tmp/base_smoke_XXXXXX)"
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

echo "==> 启动服务（端口 ${PORT}，临时 db ${DB_FILE}）..."
BASE_BACKEND_SERVER_PORT="$PORT" \
BASE_BACKEND_DB_DSN="$DB_FILE" \
BASE_BACKEND_GIN_MODE=release \
"$BIN_FILE" >"$SERVER_LOG" 2>&1 &
SERVER_PID=$!

# 等待就绪（最多 ~15s）
ready=0
for _ in $(seq 1 30); do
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

echo "==> 登录获取 token..."
LOGIN_RESP="$(curl -sf -X POST "$BASE_URL/api/auth/login" \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}')"
TOKEN="$(printf '%s' "$LOGIN_RESP" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')"

if [[ -z "$TOKEN" ]]; then
  echo "❌ 登录失败，未获取到 token" >&2
  echo "$LOGIN_RESP" >&2
  exit 1
fi
echo "==> 登录成功"

echo "==> 命中受保护路由 /api/auth/info ..."
INFO_RESP="$(curl -sf "$BASE_URL/api/auth/info" -H "Authorization: Bearer $TOKEN")"
CODE="$(printf '%s' "$INFO_RESP" | sed -n 's/^{"code":\([0-9]*\).*/\1/p')"
if [[ "$CODE" != "200" ]]; then
  echo "❌ 受保护路由返回 code=${CODE}，期望 200" >&2
  echo "$INFO_RESP" >&2
  exit 1
fi

echo "==> 命中 mp-login 接口可达性（未配置 wechat 段，期望 code=500 + 明确指引）..."
MP_RESP="$(curl -sf -X POST "$BASE_URL/api/auth/mp-login" \
  -H 'Content-Type: application/json' \
  -d '{"code":"smoke-test"}')"
MP_CODE="$(printf '%s' "$MP_RESP" | sed -n 's/^{"code":\([0-9]*\).*/\1/p')"
if [[ "$MP_CODE" != "500" ]]; then
  echo "❌ mp-login 返回 code=${MP_CODE}，期望 500（未配置 wechat 段）" >&2
  echo "$MP_RESP" >&2
  exit 1
fi
if ! printf '%s' "$MP_RESP" | grep -q "未配置"; then
  echo "❌ mp-login 响应未含「未配置」指引：" >&2
  echo "$MP_RESP" >&2
  exit 1
fi

# ============================================================================
# 数据权限断言段（tasks 7.2）
#
# 这一段是「数据范围真的生效」的唯一端到端证据：前面几条只证明接口可用，
# 只有这里能证明「同一个 token 在不同规则下看到的行数不同」。
#
# 拓扑（务必看清，否则断言会自相矛盾）：
#   部门  A(根) ── B ── C        三级链，用于验证子树展开
#   用户  u1∈B  u2∈A  u3∈C      每级各一人，admin 无部门归属（dept_id=0）
#   角色  R = dept_and_child     u2 同时绑 user 角色（提供 users:view 操作权）+ R（提供范围）
#
# u2 必须落在 A（子树的根）：dept_and_child 展开的是「用户自己 dept_id 的子树」（design D4）。
# 若把 u2 放在 C，子树只有 {C}，可见行数是 1，与「A/B/C 各一人全命中 = 3」自相矛盾。
# 只绑 R 不绑 user 角色的话，u2 会先在 PermissionRequired 吃 403，整段断言会假绿。
# ============================================================================

api() { # api <token> <method> <path> [json-body]
  local token="$1" method="$2" path="$3" body="${4:-}"
  if [[ -n "$body" ]]; then
    curl -s -X "$method" "$BASE_URL$path" \
      -H "Authorization: Bearer $token" -H 'Content-Type: application/json' -d "$body"
  else
    curl -s -X "$method" "$BASE_URL$path" -H "Authorization: Bearer $token"
  fi
}

expect_code() { # expect_code <resp> <want> <desc>
  local resp="$1" want="$2" desc="$3" got
  got="$(printf '%s' "$resp" | jq -r '.code // "none"')"
  if [[ "$got" != "$want" ]]; then
    echo "❌ $desc：期望 code=$want，实际 code=$got" >&2
    echo "$resp" >&2
    exit 1
  fi
}

echo "==> [数据权限] 1/7 admin 建三级部门 A→B→C ..."
RESP="$(api "$TOKEN" POST /api/departments '{"name":"冒烟A","parent_id":0,"leader":"甲","status":1}')"
expect_code "$RESP" 200 "建部门 A"
DEPT_A="$(printf '%s' "$RESP" | jq -r '.data.id')"
RESP="$(api "$TOKEN" POST /api/departments "{\"name\":\"冒烟B\",\"parent_id\":${DEPT_A},\"status\":1}")"
expect_code "$RESP" 200 "建部门 B（A 的下级）"
DEPT_B="$(printf '%s' "$RESP" | jq -r '.data.id')"
RESP="$(api "$TOKEN" POST /api/departments "{\"name\":\"冒烟C\",\"parent_id\":${DEPT_B},\"status\":1}")"
expect_code "$RESP" 200 "建部门 C（B 的下级）"
DEPT_C="$(printf '%s' "$RESP" | jq -r '.data.id')"
if [[ -z "$DEPT_A" || -z "$DEPT_B" || -z "$DEPT_C" ]]; then
  echo "❌ 部门 id 解析失败：A=$DEPT_A B=$DEPT_B C=$DEPT_C" >&2
  exit 1
fi

echo "==> [数据权限] 2/7 admin 建角色 R（dept_and_child）并配置范围 ..."
RESP="$(api "$TOKEN" POST /api/roles '{"name":"冒烟数据范围角色","code":"smoke_data_scope","description":"smoke","sort":99}')"
expect_code "$RESP" 200 "建角色 R"
ROLE_R="$(printf '%s' "$RESP" | jq -r '.data.id')"
RESP="$(api "$TOKEN" PUT "/api/roles/${ROLE_R}/data-scope" "{\"scope\":\"dept_and_child\",\"dept_ids\":[${DEPT_A}]}")"
expect_code "$RESP" 200 "配置角色 R 的数据范围"
SCOPE_RESP="$(api "$TOKEN" GET "/api/roles/${ROLE_R}/data-scope")"
expect_code "$SCOPE_RESP" 200 "回读角色 R 的数据范围"
if [[ "$(printf '%s' "$SCOPE_RESP" | jq -r '.data.scope')" != "dept_and_child" ]]; then
  echo "❌ 角色 R 的 scope 未写入 dept_and_child：" >&2
  echo "$SCOPE_RESP" >&2
  exit 1
fi
# 非 custom 档提交的 dept_ids 必须被忽略并清空（防切档后残留集合在下次切回 custom 时静默生效）
if [[ "$(printf '%s' "$SCOPE_RESP" | jq -r '.data.dept_ids | length')" != "0" ]]; then
  echo "❌ 非 custom 档不得保留 dept_ids，实际：" >&2
  echo "$SCOPE_RESP" >&2
  exit 1
fi

echo "==> [数据权限] 3/7 admin 建 u1(dept B) / u2(dept A) / u3(dept C)，u2 绑 user+R ..."
ROLE_USER="$(api "$TOKEN" GET /api/roles/all | jq -r '.data[] | select(.code=="user") | .id' | head -n1)"
if [[ -z "$ROLE_USER" ]]; then
  echo "❌ 未能取到内置 user 角色 id（它提供 users:view，缺它 u2 会 403）" >&2
  exit 1
fi
RESP="$(api "$TOKEN" POST /api/users "{\"username\":\"smoke_u1\",\"password\":\"123456\",\"real_name\":\"u1\",\"status\":1,\"dept_id\":${DEPT_B}}")"
expect_code "$RESP" 200 "建用户 u1（部门 B）"
RESP="$(api "$TOKEN" POST /api/users "{\"username\":\"smoke_u2\",\"password\":\"123456\",\"real_name\":\"u2\",\"status\":1,\"dept_id\":${DEPT_A},\"role_ids\":[${ROLE_USER},${ROLE_R}]}")"
expect_code "$RESP" 200 "建用户 u2（部门 A，绑 user + R）"
RESP="$(api "$TOKEN" POST /api/users "{\"username\":\"smoke_u3\",\"password\":\"123456\",\"real_name\":\"u3\",\"status\":1,\"dept_id\":${DEPT_C}}")"
expect_code "$RESP" 200 "建用户 u3（部门 C）"

ALL_TOTAL="$(api "$TOKEN" GET "/api/users?page=1&page_size=100" | jq -r '.data.total')"
if [[ "$ALL_TOTAL" != "4" ]]; then
  echo "❌ 全表用户数期望 4（admin+u1+u2+u3），实际 ${ALL_TOTAL}" >&2
  exit 1
fi

echo "==> [数据权限] 4/7 u2 登录，列表应收窄到 A/B/C 三人 ..."
U2_LOGIN="$(curl -s -X POST "$BASE_URL/api/auth/login" -H 'Content-Type: application/json' \
  -d '{"username":"smoke_u2","password":"123456"}')"
U2_TOKEN="$(printf '%s' "$U2_LOGIN" | jq -r '.data.token // empty')"
if [[ -z "$U2_TOKEN" ]]; then
  echo "❌ u2 登录失败：" >&2
  echo "$U2_LOGIN" >&2
  exit 1
fi
LIST_RESP="$(api "$U2_TOKEN" GET "/api/users?page=1&page_size=100")"
expect_code "$LIST_RESP" 200 "u2 查询用户列表"
LIST_TOTAL="$(printf '%s' "$LIST_RESP" | jq -r '.data.total')"
LIST_LEN="$(printf '%s' "$LIST_RESP" | jq -r '.data.list | length')"
if [[ "$LIST_TOTAL" != "3" ]]; then
  echo "❌ u2 的 total 期望 3（A/B/C 各一人全命中子树），实际 ${LIST_TOTAL}" >&2
  echo "$LIST_RESP" >&2
  exit 1
fi
if [[ "$LIST_LEN" != "3" ]]; then
  echo "❌ u2 的列表长度期望 3，实际 ${LIST_LEN}（total 与 list 不一致说明 Count/Find 未复用同一 query）" >&2
  echo "$LIST_RESP" >&2
  exit 1
fi
# dept_id = 0 是「未归属任何部门」的标记，绝不能被 dept 档放行（否则所有无部门用户互相可见）
if printf '%s' "$LIST_RESP" | grep -q '"dept_id":0'; then
  echo "❌ u2 的列表里出现了 dept_id=0 的用户（admin 不应落入子树范围）：" >&2
  echo "$LIST_RESP" >&2
  exit 1
fi

echo "==> [数据权限] 5/7 admin 把 R 改为 self，同一个 u2 token 再查应收窄到 1 ..."
RESP="$(api "$TOKEN" PUT "/api/roles/${ROLE_R}/data-scope" '{"scope":"self","dept_ids":[]}')"
expect_code "$RESP" 200 "把角色 R 改为 self 档"
# 关键：沿用同一个 U2_TOKEN，不重新登录——否则验证不到「范围每请求现算」
SELF_RESP="$(api "$U2_TOKEN" GET "/api/users?page=1&page_size=100")"
expect_code "$SELF_RESP" 200 "u2 以旧 token 再查用户列表"
SELF_TOTAL="$(printf '%s' "$SELF_RESP" | jq -r '.data.total')"
if [[ "$SELF_TOTAL" != "1" ]]; then
  echo "❌ 改 self 后 u2 的 total 期望 1（每请求现算，无需重登），实际 ${SELF_TOTAL}" >&2
  echo "$SELF_RESP" >&2
  exit 1
fi

echo "==> [数据权限] 6/7 u2 无写权限：POST /api/departments 应 403 ..."
FORBID_RESP="$(api "$U2_TOKEN" POST /api/departments '{"name":"冒烟越权部门","parent_id":0,"status":1}')"
expect_code "$FORBID_RESP" 403 "u2 创建部门应被 403 拦截"

echo "==> [数据权限] 7/7 断言 total 与 list 自洽且严格收窄 ..."
SELF_LEN="$(printf '%s' "$SELF_RESP" | jq -r '.data.list | length')"
if (( SELF_TOTAL < SELF_LEN )); then
  echo "❌ total(${SELF_TOTAL}) < list 长度(${SELF_LEN})，两者不自洽" >&2
  echo "$SELF_RESP" >&2
  exit 1
fi
if (( SELF_TOTAL >= ALL_TOTAL )); then
  echo "❌ 收窄后 total(${SELF_TOTAL}) 未严格小于全表用户数(${ALL_TOTAL})，范围可能完全没生效" >&2
  echo "$SELF_RESP" >&2
  exit 1
fi

echo "✅ 冒烟通过：后端可启动、可登录、可鉴权、可响应、mp-login 接口可达";
echo "✅ 数据权限通过：子树收窄=3、改 self 后同一 token 即时收窄=1、dept_id=0 未放行、无写权限 403、total 与 list 自洽"
