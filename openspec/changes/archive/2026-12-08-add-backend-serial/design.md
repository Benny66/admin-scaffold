## Context

基座后端是 Go + Gin + GORM，支持 SQLite（默认）与 MySQL。`utils` 现有 helper/jwt/response/wechat，`services` 是领域逻辑层，测试用临时 SQLite + `gorm.Open` 建表（见 `department_service_test.go` 的 `setupTestDB`）。

基座没有业务单据实体，所以取号能力在基座里只能以「机制 + 注册表」交付：业务注册表加一行，取号逻辑完全复用。

## Goals / Non-Goals

**Goals:**
- 单据号格式只有一个实现，调用方不再拼字符串。
- 「查当日最大号 +1」与业务落库在同一事务内，号段连续。
- 并发冲突有确定的重试行为，且能自动化验证 20 并发不重号。

**Non-Goals:**
- 不做分布式号段分配（Redis/DB 号段表）。
- 不做全局雪花 ID：单店并发用不上（文档「不做什么」）。
- 不提供 HTTP 接口：取号是 service 层内部能力。

## Decisions

### D1：注册表用包级 map + init 登记，不用反射扫模型

反射扫 `models` 找「哪个字段是单据号」需要额外约定（tag 或命名），且失败在运行时；注册表一行显式登记，错了启动即 panic，且新类型接入成本只有一行。代价是注册表是全局可变状态——用「重复登记 / 前缀重复直接 panic」把风险限制在启动期。

### D2：`Next` 只算号，插入交给调用方（`NextOrRetry` 收口）

算号与业务字段填充必须原子（`tx.Create(&models.Order{SerialNo: no, ...})`），把插入塞进串行逻辑就得用回调；因此提供 `NextOrRetry(tx, e, at, insert)` 让调用方在回调里写自己的 `Create`，取号 + 插入 + 重试在一个函数里闭环。

### D3：重试用「重新算号」，不用「+1 递推」

冲突说明号已被别人占用，递增 `+1` 在极端情况下会连着撞；重新执行 `MAX` 查询能直接跳到当前真实最大值之后，一次重试即可收敛。

### D4：冲突识别同时认 gorm 与驱动原文

`gorm.ErrDuplicatedKey` 需要 `TranslateError: true`，基座未开启；因此 `isDuplicateKey` 同时匹配 `unique constraint failed`（SQLite）与 `duplicate entry`（MySQL）。两种被支持驱动的错误文本都在覆盖范围内。

### D5：日界用 `DayRange` 半开区间，取号按 `LIKE '前缀+日期%'`

与后端所有日期区间口径一致（`[start, end)`）。取号查询用 `column LIKE 'OD20261208%'` 而不是范围比较：前缀长度可变时范围上界不好表达，而 LIKE 前缀匹配对唯一索引仍可走索引。

**已知限制**：重试发生在同一事务内——MySQL 的唯一键错误不会让事务失效，因此可以重试；若将来支持 PostgreSQL（事务会进入 aborted 状态）需要改为在新事务里重试。当前基座只支持 SQLite/MySQL，故不提前处理。

## Risks / Trade-offs

- **R1 全局注册表**：测试与业务共享包级状态，`RegisterSerial` 重复调用会 panic。测试用 `sync.Once` 隔离；业务应在 `init` 里只登记一次。
- **R2 4 位序号上限 9999/天/类型**：超出后位数自然增长（`TST2026120812345`），排序仍正确，但依赖定长解析的外部系统需注意。
- **R3 单连接下并发用例是串行执行**：SQLite 并发写会锁库，测试把连接数限制为 1，验证的是「不重号 + 号段连续」，不是真实多写并发；真实并发由唯一索引 + 重试兜底。
