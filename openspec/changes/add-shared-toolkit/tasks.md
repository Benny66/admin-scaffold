## 1. 共享源

- [x] 1.1 `packages/shared/src/money.js`：`yuan` / `toCents`（浮点收口）/ `formatYuan`
- [x] 1.2 `packages/shared/src/date.js`：`toRangeParams` 半开区间、`dateRangeParam(days)`、`startOfDay` / `addDays` / `formatDate` / `formatDateTime` / `diffDays`
- [x] 1.3 `packages/shared/src/phone.js`：`normalizePhone` / `isValidMainlandPhone` / `maskPhone`
- [x] 1.4 `packages/shared/src/enums.js`：`defineEnum` + `EnumUserStatus` + `EnumLogStatus`
- [x] 1.5 `packages/shared/src/request.js`：`createRequest`（token/业务码/401 去重/403/skipGlobalError/blob/网络失败）
- [x] 1.6 `packages/shared/src/export.js`：`toCSV`（BOM + 转义）/ `downloadBlob` / `downloadCSV`，非浏览器环境显式抛错
- [x] 1.7 `packages/shared/src/index.js`：统一出口

## 2. 生成与护栏

- [x] 2.1 `scripts/sync-shared.mjs`：生成到三端 `src/shared/`，带三行头（标记/源路径/sha256），清理源中已删除的旧文件
- [x] 2.2 `backend/internal/guard/shared_sync_test.go`：文件集合一致、头部 hash 与源一致、正文 hash 与源一致（手改即红）
- [x] 2.3 `Makefile`：新增 `sync-shared`
- [x] 2.4 验证护栏双向有效：手改生成文件 → 红；重跑 sync → 绿

## 3. 三端接入

- [x] 3.1 `frontend/src/utils/request.js` 改为 axios 适配器 + 工厂（Element Plus 提示、401 弹窗、清 token/userInfo/permissions）
- [x] 3.2 `mobile/src/utils/request.js` 改为 axios 适配器 + 工厂（vant Toast / Dialog）
- [x] 3.3 `miniapp/src/utils/request.js` 改为 uni.request 适配器 + 工厂（uni.showToast / showModal / reLaunch），保留 ESLint 唯一调用点豁免
- [x] 3.4 用户页、日志页状态标签改用 `EnumUserStatus` / `EnumLogStatus`

## 4. 校验

- [x] 4.1 `scripts/smoke-shared.mjs`：金额、日期（同日/跨月/跨年/近 N 天）、手机号、枚举、请求工厂（token/业务码/401 去重/skip/blob/JSON 报错/网络失败/缺 send）
- [x] 4.2 `Makefile` 新增 `smoke-shared`
- [x] 4.3 `make test` 全绿（含 `TestSharedSync`）
- [x] 4.4 `make lint` 四端通过
- [x] 4.5 PC / H5 / 小程序三端构建通过
- [x] 4.6 `node scripts/smoke-shared.mjs` 全通过（含导出 5 个用例）
- [ ] 3.5 `views/system/dict/index.vue` 的 5 处手写下载改用共享 `downloadBlob`（文件被在途 `dict-management-split` 占用，待其归档后跟进）
- [x] 4.7a 浏览器实测：登录成功并跳转 /system/user（2026-12-08）
- [x] 4.7b 浏览器实测：401 弹窗「登录已过期」+ token 清空 + 重新登录跳 /login
- [x] 4.7c 浏览器实测：同一 tick 两个并发请求同时 401，弹窗只出现 1 个
- [ ] 4.7d 浏览器实测 403 文案「没有权限执行此操作」（UI 按钮按权限隐藏，无自然入口；仅离线用例覆盖）
- [ ] 4.7e 字典导出下载（依赖 tasks 3.5 的页面迁移，未开始）

证据：/tmp/workbuddy-admin-scaffold-shared-verify.log
