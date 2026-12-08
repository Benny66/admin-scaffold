## Context

`backend/services` 是唯一允许同时接触 gorm 与业务模型的层。现有列表 service 的手写结构已经产生两处分歧：

1. `user_service.GetUserList` 特意把 `Count` 与 `Find` 复用同一个已套范围的 query，并写了长注释说明「另起 Model 会让 total 绕过范围」；
2. `dict_service` / `permission_service` 里的多列 LIKE 直接把 `a LIKE ? OR b LIKE ?` 平铺进 `Where`，与既有条件组合时缺括号（`services/datascope_scope_test.go` 已经为同类问题写过回归用例）。

也就是说：「怎么写才对」已经有定论，只是没有落成一个可复用的函数。

## Goals / Non-Goals

**Goals:**
- 分页与常见过滤收敛成一组函数，service 里只剩「哪些列可查」这一层业务声明。
- 把「空值跳过 / 零值有效 / OR 加括号 / 半开区间 / 空切片」五个易错点固化成用例。
- 迁移 3 个列表方法作为真实消费方，对外接口不变。

**Non-Goals:**
- 不做通用 Query Builder（不引入 squirrel 之类的 DSL）：gorm 链式已经够用，再加一层只是换个地方拼字符串。
- 不做软删除 / 多租户：范围条件仍由 `ApplyDataScope` 负责，本变更不碰。
- 不迁移 `dict_service`、`permission_service`：前者被在途 `dict-management-split` 占用，后者带自身分支逻辑，另行跟进。

## Decisions

### D1：`Paginate` 用泛型返回 `([]T, int64, error)`

文档给的是 `Paginate(q, page, size) (rows, total, err)`。Go 1.26 已支持泛型，`Paginate[models.User](q, 1, 10)` 能让 `rows` 保持具体类型，调用方不用写 `var list []X` 再传指针。相比「传 dest any」的写法，泛型在编译期就能发现类型写错。

### D2：不重建 query，只在传入的 query 上叠加

`Paginate` 里只有 `Count` → `Offset/Limit/Find` 两步，且都用参数 `q`。这是把 user_service 里那段注释的结论变成「结构上不可能写错」——只要用这个函数，就不存在另起 Model 的机会。

### D3：非法分页参数在服务层归一，而不是只依赖控制器

`utils.GetPageParams` 已经归一，但 service 是对外可复用的（测试、定时任务、内部调用）。在 `Paginate` 里再做一次 1/20/500 的归一，代价是一行判断，收益是「任何调用方都不会拿到负 Offset」。

### D4：`FilterEq` 只跳过 nil 与空串，不跳过零值

`if v != ""` 这种写法在 `int` 字段上会把 `status=0` 当成「没选」，导致「筛选禁用用户」返回全部用户。所以类型判断只对 string 做空串检查，`0` / `false` 一律视为有效值——用例 `TestFilterEqSkipsEmptyButKeepsZero` 锁住这一点。

### D5：`FilterLike` 自动加括号

括号是这里唯一真正踩过坑的地方。函数内部拼 `("a LIKE ? OR b LIKE ?")`，调用方不用记得加。

### D6：`FilterRange` 用 `< end`

与前端 `toRangeParams` 的「结束日补次日零点」配套。如果用 `<= end`，次日零点那一秒的数据会被算进前一天，正好是最容易出错的地方。

### D7：助手放在 `services` 而不是 `utils`

`utils` 目前不依赖 gorm，保持「纯工具」。放进 `utils` 会把 ORM 依赖下沉到最底层，也让 guard 的分层规则变复杂。

## Risks / Trade-offs

- **R1 `Paginate` 会改变「非法分页参数」的表现**：原来是算出负 Offset（SQLite 报错或返回空），现在是第 1 页。属修正，已写进 proposal 的 Impact。
- **R2 迁移后 SQL 文本变化**：`FilterLike` 多了一层括号，SQL 形状变了但语义一致；`user_service` 原有测试与 `datascope_scope_test` 覆盖了范围组合场景，`make test` 全绿。
- **R3 只迁移 3 处**：`dict_service` / `permission_service` 仍是手写，短期内存在两种写法并存。已记入 tasks 与 proposal 的「未迁移」，不做隐性承诺。
- **R4 泛型方法不能被「值接收者」以外的方式扩展**：将来若要支持 `FindAndCount` 之类的变体，需要另写函数而不是方法，可接受。
