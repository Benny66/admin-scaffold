## Why

单据号格式化与「事务内查当日最大序号 +1」的逻辑，在业务项目里散落在订单、充值、次卡、积分、导入五处，调用方各自手写表名与列名字符串——写错只在运行时炸，且每加一类单据都要复制一遍取号代码。

基座目前没有任何单据号能力（`backend/utils` 下只有 helper/jwt/response/wechat），业务项目只能继续各写各的。

来源：`docs/基座可抽取能力-功能描述.md` P1-2。

## What Changes

- 新增 `backend/utils/serial.go`：`BuildSerialNo(prefix, at, seq)` 单据号格式化，全项目唯一实现（`前缀 + yyyyMMdd + 4 位序号`）。
- 新增 `backend/services/serial.go`：`Entity` 类型与常量、内置注册表 `RegisterSerial`、`Next(tx, e, at)`、`NextOrRetry(tx, e, at, insert)`、`DayRange(t)`、`RegisteredEntities()`。
- 新增 `backend/services/serial_test.go`：格式与递增、跨日重置、半开区间、未登记类型报错、唯一索引冲突重试、并发 20 单不重号且号段连续。
- 基座没有业务单据，注册表默认为空；业务在 `init` 里一行 `RegisterSerial` 即可接入。

## Capabilities

### New Capabilities
- `backend-serial`: 单据号格式化与事务内取号的统一能力，含类型注册表、半开区间日界、冲突重试与并发不重号保证。

### Modified Capabilities
- （无）

## Impact

- 后端：`backend/utils/serial.go`、`backend/services/serial.go`、`backend/services/serial_test.go`（均为新增，不改任何既有代码路径）。
- 依赖：零新增，只用标准库与既有 gorm。
- 风险面：注册表是包级全局状态，`RegisterSerial` 对重复类型与重复前缀直接 panic（启动期暴露，而非运行期串号）。
