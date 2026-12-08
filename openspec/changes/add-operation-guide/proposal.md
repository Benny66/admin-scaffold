## Why

新用户第一次进入系统时，看到的是左侧菜单加一张空表格，不知道第一件事该做什么。基座目前没有任何「分步引导」能力，也没有「重看引导」的入口——业务项目每上一套系统，都要为每个页面重写高亮定位、气泡避让、权限过滤与「看过就不再弹」的逻辑。

在 lfd-crm（理发店门店系统）中这套逻辑被写了 895 行，且只存在于 PC 端，移动端与小程序完全没有。基座的价值在于：把这份能力做成配置驱动的一次性基建，业务侧只写一份流程表。

来源：`docs/基座可抽取能力-功能描述.md` P0-1。

## What Changes

- 新增前端引导引擎 `frontend/src/guide/`：锚点查找、遮罩挖洞高亮、聚光灯边框、手指指示、气泡定位与翻转、上一步/下一步/跳过/进度、Esc 关闭、点空白前进、路由跳转后等待目标出现、滚动与 resize 重算。
- 新增引导内容表 `frontend/src/guide/flows.js`：`GUIDE_VERSION` + `GUIDE_FLOWS`，业务只维护这一份。
- 新增三个业务接入点：`<GuideTour />`（App.vue 全局挂一次）、`<PageGuideButton />`（Layout 顶栏，「重看引导」）、`useGuide().start(key)`（代码触发）。
- 新增状态记忆：按 `userId + GUIDE_VERSION` 记「已看过」，隐私模式写入失败退化为内存标记。
- 新增权限双重过滤：流程级与步骤级，无权限的步骤跳过且不参与计数。
- 在用户管理页加三个 `data-tour` 锚点 + 一条 `system-user` 流程作为基座自带示例，验证「只写配置就能跑」。
- 新增校验脚本 `scripts/smoke-guide.mjs`：route 映射到真实页面文件、target 在该页面存在、permission 在权限表登记。
- 新增后端护栏 `backend/internal/guard/guide_flow_test.go`：把「flows 里引用的权限码必须已在 router.go 登记」「每个流程 key 唯一」「校验脚本存在」编译成会红的静态检查。

## Capabilities

### New Capabilities
- `operation-guide`: 配置驱动的分步引导引擎，含内容表契约、三接入点、交互与状态记忆、权限过滤、健壮性与配套校验。

### Modified Capabilities
- （无）现有主规格的行为不变；本变更只新增能力。

## Impact

- 前端：`frontend/src/guide/`（新增）、`App.vue`、`layout/Layout.vue`、`views/system/user/index.vue`（加锚点）。
- 脚本：`scripts/smoke-guide.mjs`（新增）、`Makefile`（新增 `smoke-guide` 目标）。
- 后端：`backend/internal/guard/guide_flow_test.go`（新增，只读静态校验，不改业务代码）。
- 依赖：零新增（不引入 driver.js / intro.js 等第三方引导库）。
- 权限：复用既有权限码（`users:view` / `users:create` / `users:edit`），不改权限表。
