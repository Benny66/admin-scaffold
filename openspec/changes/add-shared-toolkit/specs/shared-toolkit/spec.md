## ADDED Requirements

### Requirement: 单一源与生成副本

三端共享工具 MUST 只有一份源：`packages/shared/src/*.js`。各端 `src/shared/*.js` MUST 由 `scripts/sync-shared.mjs` 生成，生成文件 MUST 带三行头（`AUTO-GENERATED FILE. DO NOT EDIT.` / `source: <相对路径>` / `sha256: <源文件哈希>`），MUST NOT 被手工编辑。

#### Scenario: 修改共享实现
- **WHEN** 维护者改 `packages/shared/src/money.js` 并执行 `make sync-shared`
- **THEN** 三端 `src/shared/money.js` 同步更新，头部 sha256 与新源一致

#### Scenario: 手改生成文件
- **WHEN** 有人直接编辑 `frontend/src/shared/money.js`（未改源）
- **THEN** `make test` 中的 `TestSharedSync` 失败并指出该文件正文与源不一致

#### Scenario: 改了源忘记同步
- **WHEN** 源文件已更新但未运行 `sync-shared`
- **THEN** 护栏失败，并提示运行 `node scripts/sync-shared.mjs`

### Requirement: 金额口径唯一

三端 MUST 使用 `yuan(cents)`、`toCents(value)`、`formatYuan(cents)`，MUST NOT 在页面里自行 `cents / 100` 或 `value * 100`。`toCents` MUST 对二进制浮点误差收口（`1.005` → `101`，`0.1 + 0.2` → `30`）。

#### Scenario: 元分互转
- **WHEN** 调用 `yuan(1999)` 与 `toCents(19.99)`
- **THEN** 分别返回 `19.99` 与 `1999`

#### Scenario: 浮点边界
- **WHEN** 调用 `toCents(1.005)`
- **THEN** 返回 `101`，不得因 `100.49999999999999` 少一分

### Requirement: 日期区间半开

日期区间 MUST 经 `toRangeParams(start, end)` 或 `dateRangeParam(days)` 生成：`start` 为起始日 `00:00:00`，`end` MUST 补到结束日的次日 `00:00:00`。选「今天到今天」时 MUST 满足 `start < end`。

#### Scenario: 同一天查询
- **WHEN** 用户选择起止都是 2026-12-08
- **THEN** 参数为 `start=2026-12-08 00:00:00`、`end=2026-12-09 00:00:00`，当天数据可被查到

#### Scenario: 跨月跨年
- **WHEN** 结束日为 2026-12-31 或 2026-02-28
- **THEN** `end` 分别为 `2027-01-01 00:00:00` 与 `2026-03-01 00:00:00`

#### Scenario: 最近 N 天
- **WHEN** 以 2026-12-08 调用 `dateRangeParam(7)`
- **THEN** 起点为 `2026-12-02 00:00:00`，终点为 `2026-12-09 00:00:00`

### Requirement: 手机号口径

三端 MUST 使用 `normalizePhone`、`isValidMainlandPhone`、`maskPhone`。`normalizePhone` MUST 去掉非数字字符并剥离 `86` / `0086` 前缀；`maskPhone` MUST NOT 原样返回 11 位号码。

#### Scenario: 带格式的号码
- **WHEN** 输入 `+86 138-0013-8000`
- **THEN** 归一为 `13800138000`，校验通过，脱敏为 `138****8000`

#### Scenario: 非法号码
- **WHEN** 输入 `12800138000`（第二位为 2）
- **THEN** `isValidMainlandPhone` 返回 false

### Requirement: 枚举单一维护

枚举 MUST 用 `defineEnum(pairs)` 定义，提供 `options`、`labelOf`、`valueOf`、`has`。业务新增枚举 MUST 只改 `packages/shared/src/enums.js` 一处，MUST NOT 在页面里写 `status === 1 ? '启用' : '禁用'`。

#### Scenario: 新增一个枚举
- **WHEN** 在 enums.js 追加 `EnumOrderStatus`
- **THEN** 同步后三端可直接 `import { EnumOrderStatus } from '@/shared/enums'` 使用，页面无需各自维护映射表

#### Scenario: 未知取值
- **WHEN** `labelOf(9)` 在只有 0/1 的枚举上调用
- **THEN** 返回空串，模板不出现 `undefined`

### Requirement: 请求工厂契约

三端 MUST 通过 `createRequest({ baseURL, getToken, send, onUnauthorized, onError, onSuccess })` 获得请求实例，MUST NOT 各自重写拦截器。工厂 MUST：自动附加 `Authorization: Bearer <token>`；业务码 200 返回业务体；非 200 提示并 reject；401 并发时只触发一次 `onUnauthorized`；`skipGlobalError` 时跳过全局提示并返回内联错误；`responseType: 'blob'` 时返回 `{ data, headers }`；网络失败给出固定文案。

#### Scenario: 小程序接入
- **WHEN** 小程序端把 `uni.request` 封装成 `send` 传给工厂
- **THEN** token、401、403、业务码、skipGlobalError 行为与 PC/H5 完全一致，无需再写一份拦截器

#### Scenario: 登录页错误内联
- **WHEN** 登录请求带 `skipGlobalError: true` 且服务端返回 401
- **THEN** 不弹全局提示、不清 token，reject 的 Error 携带服务端 message

#### Scenario: 导出失败
- **WHEN** 导出接口返回 HTTP 200 但业务码非 200
- **THEN** 按业务错误提示并 reject，不得把错误 JSON 当成文件下载

### Requirement: 导出能力

三端 MUST 用 `toCSV(rows, columns)` 生成 CSV、用 `downloadBlob(data, filename, mime)` 下载文件，MUST NOT 在页面里各写一遍 `new Blob + createObjectURL + a.click`。`toCSV` MUST 带 UTF-8 BOM，MUST 对逗号 / 双引号 / 换行加引号转义，`null` 与 `undefined` MUST 转空串。`downloadBlob` MUST 在非浏览器环境（小程序 / node）显式抛错，MUST NOT 静默失败。

#### Scenario: Excel 打开乱码
- **WHEN** 用 `toCSV` 导出含中文的表头与数据
- **THEN** 文本以 BOM 开头，Excel 直接打开不乱码

#### Scenario: 内容含分隔符
- **WHEN** 单元格值为 `a,b`、双引号包裹的内容或含换行的文本
- **THEN** 该格整体加引号、内部双引号翻倍，列不错位

#### Scenario: 小程序里误用下载
- **WHEN** 在无 `document` 的环境调用 `downloadBlob`
- **THEN** 抛出明确错误（提示小程序应改用 `uni.downloadFile`），不静默

### Requirement: 不引入 monorepo

共享 MUST 用「复制生成」而非 workspace/monorepo：三端各自 `install` 与独立 vite 构建 MUST 保持不变。

#### Scenario: 独立构建
- **WHEN** 只进入 `frontend/` 执行 `npm run build`
- **THEN** 构建成功，不依赖根目录 workspace 配置
