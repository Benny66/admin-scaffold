## Why

PC / H5 / 小程序三端各有一份 `utils/request.js`，靠人工同步。lfd-crm 里已经出现真实分歧：日期区间在移动端自己补了「次日」规避后端半开区间，PC 端原样传用户选的日期，导致选「今天到今天」查不到单——同一套逻辑，两端结果不同。

基座现在也有三份 `request.js`（102 / 93 / 127 行），且没有任何金额/日期/手机号的公共实现，业务项目一接就会复制第四份。

来源：`docs/基座可抽取能力-功能描述.md` P1-1。

## What Changes

- 新增单一源 `packages/shared/src/`：`money.js`（元/分）、`date.js`（半开区间）、`phone.js`（归一/校验/脱敏）、`enums.js`（`defineEnum` + 基座枚举）、`request.js`（请求工厂）、`export.js`（`toCSV` / `downloadBlob` / `downloadCSV`，P2-1 导出能力）。
- 新增 `scripts/sync-shared.mjs`：把源文件生成到 `frontend/src/shared/`、`mobile/src/shared/`、`miniapp/src/shared/`，生成文件带三行头（自动生成标记 / 源路径 / sha256）。
- 新增护栏 `backend/internal/guard/shared_sync_test.go`：逐文件比对 sha256，源改未同步、生成文件被手改都让 `make test` 变红。
- 新增 `scripts/smoke-shared.mjs`：19 个行为用例（金额四舍五入、同日区间补次日、跨月跨年、手机号归一/脱敏、枚举双向、请求工厂 token/业务码/401 去重/skipGlobalError/blob/网络失败、导出的 BOM 与转义）。
- 改造三端 `utils/request.js` 为薄适配器：只注入传输层（axios / uni.request）与提示回调，带 token、业务码、401/403、skipGlobalError 全部走共享工厂。
- 用户页与日志页的状态标签改用共享枚举，作为「改一次三端生效」的真实消费方。
- `Makefile` 新增 `sync-shared` / `smoke-shared`。

## Capabilities

### New Capabilities
- `shared-toolkit`: 三端共享工具层的单一源、生成与一致性护栏，以及金额/日期区间/手机号/枚举/请求工厂的口径。

### Modified Capabilities
- （无）三端请求行为保持不变（含 skipGlobalError、401 弹窗、blob 下载）。

## Impact

- 新增：`packages/shared/src/*`、三端 `src/shared/*`（生成）、`scripts/sync-shared.mjs`、`scripts/smoke-shared.mjs`、`backend/internal/guard/shared_sync_test.go`。
- 修改：`frontend/src/utils/request.js`、`mobile/src/utils/request.js`、`miniapp/src/utils/request.js`、`frontend/src/views/system/{user,log}/index.vue`、`Makefile`。
- 构建：三端仍各自 install + 独立 vite，**不引入** monorepo/workspace（文档「不做什么」）。
- 依赖：零新增。
- 风险：请求层是鉴权链路的一部分，替换后用三端构建 + lint + 共享层用例覆盖，浏览器端登录/401 行为需人工回归。
