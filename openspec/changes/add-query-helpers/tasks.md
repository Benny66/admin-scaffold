## 1. 助手实现

- [x] 1.1 `services/query.go`：`Paginate[T]`（同一 query 上 Count + 分页，非法参数归一 1/20、上限 500，空结果返回非 nil 空切片）
- [x] 1.2 `FilterEq`：跳过 nil 与空串，`0` / `false` 有效
- [x] 1.3 `FilterLike`：多列 OR 整体加括号，空白关键字跳过
- [x] 1.4 `FilterRange`：半开区间 `[start, end)`，单端可省略
- [x] 1.5 `FilterIn`：空切片跳过，不生成 `IN ()`

## 2. 用例

- [x] 2.1 `services/query_test.go`：分页首页/末页/total 不变
- [x] 2.2 非法 page/size 归一（0、负数）
- [x] 2.3 空结果为非 nil 空切片
- [x] 2.4 `FilterEq` 空串跳过、`0` 有效、nil 跳过
- [x] 2.5 `FilterLike` 命中 / 空白跳过 / 空列跳过
- [x] 2.6 `FilterLike` 与既有 `status=0` 组合时的括号回归
- [x] 2.7 `FilterRange` 半开区间（含 end 边界行被排除）
- [x] 2.8 `FilterRange` 单端、两端皆空
- [x] 2.9 `FilterIn` 命中与空切片
- [x] 2.10 四个过滤函数链式组合
- [x] 2.11 跨年区间（12-31 → 次年 01-01 零点）仍命中当天最后一秒
- [x] 2.12 `make test` 全绿

## 3. 迁移消费方

- [x] 3.1 `user_service.GetUserList` 改用 `FilterLike` + `Paginate`（保留 Preload、范围 query 复用、`id DESC`）
- [x] 3.2 `log_service.GetOperationLogList` 改用助手
- [x] 3.3 `log_service.GetLoginLogList` 改用助手
- [ ] 3.4 `dict_service` / `permission_service` 迁移（前者被在途 `dict-management-split` 占用，另行跟进）
- [x] 3.5 浏览器手测：用户列表、操作日志、登录日志的关键字搜索与翻页（2026-12-08 实测，证据 /tmp/workbuddy-admin-scaffold-list-query-verify.log）
