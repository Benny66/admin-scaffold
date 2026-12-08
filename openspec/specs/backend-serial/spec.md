# backend-serial Specification

## Purpose

TBD - created by archiving change add-backend-serial. Update Purpose after archive.

## Requirements

### Requirement: 单据号格式唯一实现

项目 MUST 只通过 `utils.BuildSerialNo(prefix, at, seq)` 生成单据号，格式为 `前缀 + yyyyMMdd + 4 位序号`（如 `OD202612080001`）。任何 service MUST NOT 自行拼接单据号。

#### Scenario: 生成当日第一张单据
- **WHEN** 前缀为 `TST`、日期为 2026-12-08、序号为 1
- **THEN** 返回 `TST202612080001`

#### Scenario: 序号超过四位
- **WHEN** 当日第 12345 张单据
- **THEN** 返回 `TST2026120812345`（不截断，位数自然增长）

### Requirement: 单据类型注册表

单据的落库位置 MUST 集中登记在一处：`RegisterSerial(entity, table, column, prefix)`。新增一类单据 MUST 只需要在注册表加一行，MUST NOT 修改任何取号代码。同一 `entity` 重复登记、或两个类型使用相同前缀（会串号）MUST 在登记时直接 panic。

#### Scenario: 新增一类单据
- **WHEN** 业务在 init 里调用 `RegisterSerial(EntityRecharge, "recharges", "serial_no", "RC")`
- **THEN** 之后所有 `Next(tx, EntityRecharge, at)` 都能取号，不需要改动 serial.go

#### Scenario: 前缀重复
- **WHEN** 两个类型都登记前缀 `OD`
- **THEN** 服务启动即 panic 并指出冲突类型，而不是上线后两类单据互相串号

### Requirement: 事务内取号

`Next(tx, entity, at)` MUST 在调用方事务内使用，返回该类型「当日下一个」单据号；`tx` 为 nil MUST 报错，未登记的类型 MUST 报错并列出已登记类型。取号本身 MUST NOT 插入业务数据。

#### Scenario: 未登记类型
- **WHEN** 调用 `Next(tx, Entity("unknown"), at)`
- **THEN** 返回错误，错误信息包含已登记的类型列表

#### Scenario: 漏传事务
- **WHEN** 调用 `Next(nil, e, at)`
- **THEN** 返回明确错误，提示必须在事务内调用

### Requirement: 半开区间日界

`DayRange(t)` MUST 返回 `t` 所在自然日的 `[start, end)`：`start` 为当日零点，`end` 为次日零点，二者相差 24 小时。跨日后序号 MUST 从 `0001` 重新开始。

#### Scenario: 跨日取号
- **WHEN** 12-08 23:59 取到 `0001`，12-09 00:01 再次取号
- **THEN** 返回 `TST202612090001`，而不是继续 `0002`

### Requirement: 唯一索引冲突重试

`NextOrRetry(tx, entity, at, insert)` MUST 在 `insert` 返回唯一索引冲突时重试一次（重新算号后再次插入）；非冲突错误 MUST 直接返回，不做重试；两次仍冲突 MUST 返回带原始错误的失败。

#### Scenario: 并发对手抢先插入
- **WHEN** 取号得到 `0002` 时该号已被对方提交
- **THEN** 自动重算并插入 `0003`，调用方拿到 `0003` 且无错误

### Requirement: 并发不重号

单店并发场景下，同一类型、同一天 MUST NOT 产生重复单据号；20 个并发请求取号并落库后 MUST 得到 20 个互不相同且连续的号（`0001`…`0020`）。

#### Scenario: 20 单并发
- **WHEN** 20 个 goroutine 各自在事务内取号并插入
- **THEN** 20 条记录号互不相同、连续无跳号，且全部成功
