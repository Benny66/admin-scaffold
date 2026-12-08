# 变更状态

mode: standard
档位: M
形态: 网页（PC 基座前端）
技术栈: Vue 3.4 + Vue Router 4 + Pinia + Element Plus 2.6 + Vite 5；校验用 Node 22 + Go test（internal/guard）
验收方式: make test / make lint / node scripts/smoke-guide.mjs / cd frontend && npm run build / 浏览器手测（待人工确认）
更新: 2026-12-08

## 口径

已定口径（来源：`docs/基座可抽取能力-功能描述.md` P0-1，用户指定按其开发）：
1. 内容表路径固定 `src/guide/flows.js`，导出 `GUIDE_VERSION` + `GUIDE_FLOWS`，字段与文档示例一致。
2. 三个接入点固定为 `<GuideTour />` / `<PageGuideButton />` / `useGuide().start(key)`。
3. 已看过维度固定为 `userId + GUIDE_VERSION`；权限为流程级 + 步骤级双重过滤，跳过步骤不计数。
4. 不做什么：多语言、服务端下发、完成率埋点、录屏式引导（均来自文档「不做什么」）。

推断口径（待确认）：
1. 本期只落 PC 端，移动端/小程序接入不在本次范围 → 若否决需扩到 mobile/ 与 miniapp/。
2. route → 页面文件按目录约定映射（`/system/user` → `views/system/user/index.vue`），约定外路由需在脚本 overrides 登记 → 若否决改为解析 router/index.js 全量。

## 闸门

- 用户原话：「按照 docs/基座可抽取能力-功能描述.md 来开发」，文档本身固定了对外契约与验收标准，视为蓝图预授权；摘要已向用户展示。
- 在途变更 `fix-mobile-deploy-runtime`（12/13）、`dict-management-split`（27/29）均卡在人工手测，本变更不触碰它们的产物与文件。

## 进度

实现批次：第 1 批 = 组 1+2+3（主文件 `GuideTour.vue`），第 2 批 = 组 4+5（校验与验收）。

## 验收（2026-12-08）

结论：**通过（含待人工确认）**

四层覆盖：
- 构建：`frontend npm run build` 通过
- 逻辑：`make smoke-guide`（内容表 1 流程 / 3 步骤 / 锚点全命中）、`backend/internal/guard/guide_flow_test.go`
- 交互：浏览器实测（Aha Browser Use）——首登自动弹 1/3 → 2/3 → 3/3 → 完成关闭；重看入口重开；`guide_seen_1_v1` 落盘；tester2 仅 `users:view` 时为 1/2 → 2/2（新增用户步跳过且不计数），本地键 `guide_seen_3_v1` 与 admin 隔离；日志页不渲染重看按钮
- 视觉：截图 /tmp/wb-shots/{guide-step1,guide-step3}.png

证据日志：`/tmp/workbuddy-admin-scaffold-guide-verify.log`

待人工确认：
1. Esc 关闭引导（本轮用跳过/完成关闭）
2. ≤375px 超窄视口下气泡不出界

