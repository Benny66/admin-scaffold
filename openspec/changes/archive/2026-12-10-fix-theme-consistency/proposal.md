## Why

用户反馈：移动端有些按钮的样式和主题色不一致，风格割裂；PC 端同样存在。

实测根因有三层，都是「同一个主色被三处各写一遍」导致的：

1. **移动端从未接入 Vant 主色**。`colorExtract.deriveThemeVars` 只派生 Element Plus 的 `--el-color-primary*` 与 `--brand-*`，没有派生 Vant 的 `--van-primary-color`（其底层是 `--van-blue`）。结果：登录页渐变、工作台 hero 跟着品牌色变，而 `van-button`、`van-tag`、`van-tabbar` 选中态、`van-checkbox`、`van-switch` 永远停在 Vant 默认蓝 `#1989fa`。
2. **移动端组件硬编码主色**。`QuickActions.vue` 把主操作格写死 `#1989fa` / 浅底 `#ecf5ff`；`Home.vue` 的 hero 渐变写死 `#1989fa → #3f6ef5`。
3. **无 logo 时两端默认色不同**。`brand-color-extract` 现行口径是「回退 = 不注入」，于是无 logo 时桌面端按钮是 Element Plus 的 `#409eff`、登录渐变 fallback 是 `#1f6feb`、移动端是 `#1989fa`——同一套界面里三个蓝。

## What Changes

- `deriveThemeVars` 增加 Vant 变量族（`--van-blue`、`--van-primary-color`），使 Vant 全组件跟随品牌色。
- 新增 `applyDefaultTheme()`：无 logo / 提取失败 / 异常时**注入统一默认品牌色**（`DEFAULT_PRIMARY = #1f6feb`、`DEFAULT_BRAND_TO = #0d3b8c`），替换原来的「清空不注入」。两端默认色自此一致。
- 清理硬编码主色：`QuickActions.vue` 的 `#1989fa` / `#ecf5ff`、`Home.vue` hero 渐变、两端 `Login.vue` 的 fallback 值（移动端 `#1989fa` → `#1f6feb`）、`GuideTour.vue` 的 `#409eff` fallback。
- 新增护栏 `scripts/smoke-theme-consistency.mjs`（`make smoke-theme`）：扫描两端 `.vue/.css`，主色 hex 只允许出现在 `var(--x, #hex)` fallback 里；校验 Vant 变量已派生、两端 `colorExtract.js` 字节一致。
- 修订主规格 `brand-color-extract` 的回退口径（原「不得注入默认值」被本次有意推翻）。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `brand-color-extract`：回退口径由「不注入、交给各端 fallback」改为「注入统一默认主题」；主题变量族必须覆盖 Vant 主色；组件样式禁止硬编码主色。

## Impact

- 前端：`frontend/src/utils/colorExtract.js`、`frontend/src/stores/app.js`、`frontend/src/views/Login.vue`、`frontend/src/guide/GuideTour.vue`。
- 移动端：`mobile/src/utils/colorExtract.js`、`mobile/src/stores/app.js`、`mobile/src/views/Login.vue`、`mobile/src/views/Home.vue`、`mobile/src/components/QuickActions.vue`。
- 工具：新增 `scripts/smoke-theme-consistency.mjs`、`Makefile` 的 `smoke-theme`。
- 观感变化（预期）：无 logo 时桌面端主按钮由 `#409eff` 变为 `#1f6feb`，移动端由 `#1989fa` 变为 `#1f6feb`——这正是本次要的统一结果。
- 不影响后端接口；`backend/internal/guard/color_extract_test.go` 继续强制两端实现逐字节一致。
