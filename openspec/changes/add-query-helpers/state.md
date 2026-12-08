# 变更状态

mode: standard
档位: S
形态: 后端能力（Go service 层查询助手）
技术栈: Go 1.26 + GORM（泛型 Paginate），测试用临时 SQLite
验收方式: go test ./services/ -run "Paginate|Filter|Query" / make test / make lint
更新: 2026-12-08

## 口径

已定口径（来源：`docs/基座可抽取能力-功能描述.md` P2-2）：
1. 对外函数：`Paginate[T]`、`FilterEq` / `FilterLike` / `FilterRange` / `FilterIn`，全部返回 `*gorm.DB`（Paginate 除外）。
2. 过滤一律「值为空就跳过」：nil、空串、空白关键字、空切片。
3. 区间为半开 `[start, end)`，与前端「结束日补次日零点」配套。
4. Count 与 Find 必须复用同一个 query（行级范围不能被 total 绕过）。

推断口径（待确认）：
1. 文档写 `Paginate(q, page, size) (rows, total, err)`，实现用泛型 `Paginate[T](q, page, size)` 达成同一形状 → 若要求非泛型签名（如 `dest any`），需改调用点。
2. 分页上限封顶 500（文档未规定） → 若业务有「一次导出全表」的需求，应走专门的导出接口而不是放大 size。
3. `FilterEq` 把 `0` / `false` 视为有效值（不跳过） → 若某些页面需要「0 表示未筛选」，需在调用侧显式判断。
4. 排序不入参（`Paginate` 不猜默认序），由调用方 `.Order()` → 若希望统一默认 `id DESC`，需加参数。

## 闸门

- 用户原话「按照 docs/基座可抽取能力-功能描述.md 来开发」，文档固定契约，视为蓝图预授权。
- `dict_service` / `permission_service` 未迁移：前者被在途 `dict-management-split` 占用，后者另有分支逻辑；已在 proposal/tasks 显式标注，不做隐性承诺。

## 进度

单批完成：`services/query.go` + `services/query_test.go`（12 个用例）+ 3 处列表方法迁移。

## 验收（2026-12-08）

结论：**通过**

- 构建：`go vet ./...`、`make lint` 通过
- 逻辑：`services/query_test.go` 12 个用例（分页边界、零值语义、OR 括号、半开区间、空切片、链式）；`make test` 全绿
- 集成：`make smoke` 通过，含数据权限 7 步（子树收窄=3、改 self 后同一 token 收窄=1、total 与 list 自洽）—— 正是 `Paginate` 复用同一 query 的关键断言
- 交互：浏览器实测——用户列表 tester1 → 4 条 + 翻页；操作日志 users → 12 条 / zzz → 0 条 + 翻页；登录日志 tester2 → 1 条 + 重置

证据日志：`/tmp/workbuddy-admin-scaffold-list-query-verify.log`

