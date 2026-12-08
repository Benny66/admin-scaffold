## ADDED Requirements

### Requirement: 分页查询复用同一 query

`Paginate` MUST 在调用方传入的**同一个** `*gorm.DB` 上先 `Count` 再 `Offset/Limit/Find`，MUST NOT 另起 `Model(...)` 重建 query（否则行级范围与过滤条件会被 total 绕过）。

#### Scenario: 行级范围下的 total
- **WHEN** 列表 query 先套了数据范围（`ApplyDataScope`）再交给 `Paginate`
- **THEN** `total` 与「当前页行数 ≤ 范围」一致，不出现「列表 3 条、total 10 条」

#### Scenario: 空结果
- **WHEN** 条件命中 0 行
- **THEN** 返回非 nil 的空切片与 `total=0`，不得返回 nil 切片（前端 `data.list` 会拿到 null）

### Requirement: 非法分页参数归一

`Paginate` MUST 把 `page < 1` 归一为 1、`size < 1` 归一为 20、`size > 500` 封顶 500，MUST NOT 让负 Offset 或 `LIMIT 0` 流出。

#### Scenario: 传 0 / 负数
- **WHEN** 调用 `Paginate(q, 0, 0)` 或 `Paginate(q, -3, -1)`
- **THEN** 按第 1 页 20 条返回，不报错、不返回空列表

### Requirement: 过滤链的空值语义

过滤函数 MUST 在值为 `nil`、空串、纯空白关键字、空切片时**跳过**该条件；MUST NOT 把 `0` 或 `false` 当成空值跳过。

#### Scenario: 状态筛选 0
- **WHEN** `FilterEq(q, "status", 0)`
- **THEN** 生成 `status = 0` 条件（0 是有效枚举值）

#### Scenario: 空关键字
- **WHEN** `FilterLike(q, []string{"name"}, "   ")`
- **THEN** 不加条件，返回全部行

#### Scenario: 空 IN 列表
- **WHEN** `FilterIn(q, "name", nil)`
- **THEN** 不加条件，不得生成 `IN ()`

### Requirement: 多列模糊匹配整体加括号

`FilterLike` 生成的多列条件 MUST 整体包在括号内，MUST NOT 让 OR 与外层既有 `AND` 条件平铺。

#### Scenario: 与既有条件组合
- **WHEN** query 已有 `status = 0`，再叠加 `FilterLike(["name","created_at"], "alice")` 且 alice 那条是 status=1
- **THEN** 结果必须为 0 行（若不加括号会串成 `status=0 AND name LIKE ... OR created_at LIKE ...` 而多返回 1 行）

### Requirement: 区间过滤为半开区间

`FilterRange` MUST 生成 `col >= start` 与 `col < end`，MUST NOT 用 `<= end`；两端都为空时 MUST 跳过，只传一端时 MUST 只加那一端。

#### Scenario: 结束日零点那一行
- **WHEN** 行的字段值恰好等于 `end`（次日零点）
- **THEN** 该行 MUST 被排除

#### Scenario: 省略一端
- **WHEN** 只传 `start` 或只传 `end`
- **THEN** 只生成对应的一端条件，另一端不加
