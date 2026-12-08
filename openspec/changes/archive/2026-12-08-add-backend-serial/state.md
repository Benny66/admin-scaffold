# 变更状态

mode: standard
档位: S
形态: 后端能力（Go service 层）
技术栈: Go 1.25 + GORM 1.30（SQLite/MySQL 双驱动），测试用临时 SQLite
验收方式: go test ./services/ -run "Next|DayRange" / make test / make lint
更新: 2026-12-08

## 口径

已定口径（来源：`docs/基座可抽取能力-功能描述.md` P1-2）：
1. 对外函数为 `Next(tx, e, at)` / `DayRange(t)`，类型用 `Entity` 常量。
2. 内置注册表 `{entity: {table, column, prefix}}`，前缀集中一处；唯一索引冲突重试一次。
3. 不做分布式号段分配、不做全局雪花 ID。

推断口径（待确认）：
1. 基座无业务单据，注册表默认为空，业务 init 时用 `RegisterSerial` 登记一行 → 若要求基座预置订单/充值等实体，需先落对应 models。
2. 单据号格式定为 `前缀 + yyyyMMdd + 4 位序号`（文档只给了 `BuildSerialNo` 名字，未给格式） → 若已有存量格式，需按存量口径调整。

## 闸门

- 用户原话「按照 docs/基座可抽取能力-功能描述.md 来开发」，文档固定契约，视为蓝图预授权。
- 在途变更 `fix-mobile-deploy-runtime`、`dict-management-split` 不做改动。

## 进度

单批完成：utils/serial.go + services/serial.go + serial_test.go。

## 验收（2026-12-08）

结论：**通过**

- 构建：`go vet ./...`、`make lint` 通过
- 逻辑：`go test ./services/ -run "Serial|Next|DayRange"` 7 个用例全过：格式递增、跨日重置、DayRange 半开 24h、未登记实体报错、nil tx 报错、唯一冲突重试拿到下一号、20 并发事务内取号不重号且 0001…0020 连续
- 集成：`make test` 全绿；`make smoke` 通过（后端可启动/登录/鉴权）
- 交互/视觉：无 UI，不适用

证据日志：`/tmp/workbuddy-admin-scaffold-serial-verify.log`
