## Why

每个列表 service 都在重复同一段样板：

```go
query := database.DB.Model(&models.X{})
if keyword != "" {
    query = query.Where("name LIKE ? OR code LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
}
if err := query.Count(&total).Error; err != nil { return nil, 0, err }
if err := query.Order("id DESC").Offset((page-1)*pageSize).Limit(pageSize).Find(&list).Error; err != nil { ... }
```

基座里 `user_service`、`log_service`（两处）、`dict_service`、`permission_service` 各写一遍，且写法有分歧：有的用 `status = ?` 拼、有的把 OR 条件不加括号（与既有 `WHERE` 串起来会多查行，`datascope_scope_test.go` 已经踩过这个坑）。

来源：`docs/基座可抽取能力-功能描述.md` P2-2。

## What Changes

- 新增 `backend/services/query.go`：
  - `Paginate[T](q, page, size) ([]T, int64, error)`：在**同一个** query 上 Count + Offset/Limit/Find，page/size 非法时归一（1 / 20，上限 500）。
  - `FilterEq(q, col, v)`：`nil` / 空串跳过，`0` 与 `false` 有效。
  - `FilterLike(q, cols, kw)`：多列 OR 且**整体加括号**，关键字空白跳过。
  - `FilterRange(q, col, start, end)`：半开区间 `[start, end)`，与前端「结束日补次日零点」对齐；单端可省略。
  - `FilterIn(q, col, vals)`：空切片跳过（不生成非法 `IN ()`）。
- 迁移 `GetUserList`、`GetOperationLogList`、`GetLoginLogList` 到上述助手（含行级范围 query 复用，total 不越权）。
- 新增 `services/query_test.go`：12 个用例覆盖分页边界、零值语义、OR 括号、半开区间、空切片与链式组合。

## Capabilities

### New Capabilities
- `query-helpers`: 分页与过滤链的口径，以及「条件必须叠加在同一个 query 上」的约束。

### Modified Capabilities
- `system-user-list` / `system-log-list` 的查询实现改为调用助手，对外接口与响应结构不变。

## Impact

- 新增：`backend/services/query.go`、`backend/services/query_test.go`。
- 修改：`backend/services/user_service.go`、`backend/services/log_service.go`。
- 依赖：零新增（只用已有的 gorm）。
- 风险：`Paginate` 会对非法 page/size 归一（原来会算出负 Offset）。控制器已由 `utils.GetPageParams` 归一，正常链路行为不变；越界 size 现在封顶 500，属有意的防滥用。
- 未迁移：`dict_service`、`permission_service`（前者正被在途 `dict-management-split` 占用）。
