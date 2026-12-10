## MODIFIED Requirements

### Requirement: 提取失败时回退默认蓝色

当 `extractDominantColor` 返回 null、`logo` 字段为空、或 `applyBrandTheme` 抛出任何异常时，系统 MUST 注入一套**统一的默认品牌主题**，而不是撤销变量交给各端 CSS fallback。

默认主题 MUST 由 `deriveThemeVars(DEFAULT_PRIMARY)` 生成，其中 `DEFAULT_PRIMARY` 为 `#1f6feb`、派生的 `--brand-to` 为 `#0d3b8c`；桌面端与移动端 MUST 使用同一组默认值。

**理由（推翻原「不注入」口径）**：原口径追求「回退结果与改动前逐像素一致」，代价是同一个主色被三处各写一遍——桌面端 Element Plus 默认 `#409eff`、两端登录页 fallback `#1f6feb` / `#1989fa`。品牌色一旦提取成功，按钮与登录渐变还会分别走两套变量，割裂更明显。统一注入后，主色只有 `deriveThemeVars` 一个真相。

#### Scenario: 无 logo 时使用默认主题
- **WHEN** `/api/system/info` 返回的 `logo` 为空
- **THEN** 不执行 Canvas 提取，直接注入默认主题；桌面端主按钮、移动端主按钮与两端登录渐变均为 `#1f6feb`

#### Scenario: 提取失败时使用默认主题
- **WHEN** `extractDominantColor` 返回 null（图加载失败 / 纯灰 / 全透明）
- **THEN** 注入默认主题，全站主色为 `#1f6feb`，不残留上一次的旧变量

#### Scenario: 已注入后切换品牌
- **WHEN** 先从有色 logo 提取成功，随后配置改为无 logo
- **THEN** 默认主题覆盖旧值，不出现两套变量混用的中间态

### Requirement: 派生 Element Plus 主题变量族

`deriveThemeVars` MUST 派生 Element Plus 的 `--el-color-primary` 及其 light/dark 变体与 `--brand-*`；并 MUST 同时派生 Vant 的主色变量 `--van-blue` 与 `--van-primary-color`，取值均为主色——移动端 Vant 组件的按钮、标签、开关、tabbar 选中态最终都读这两个变量，只派生 Element Plus 一侧会让移动端停留在 `#1989fa`。

#### Scenario: 品牌色变化后 Vant 组件跟随
- **WHEN** 从 logo 提取到主色 `#c0392b` 并注入
- **THEN** `van-button[type=primary]` 背景、`van-tag`、`van-checkbox` 选中框、`van-switch` 打开态、`van-tabbar` 选中项均为 `#c0392b`，不再是 `#1989fa`

#### Scenario: 品牌色与 Element Plus 一致
- **WHEN** 同一主色注入后对比 PC 与移动端
- **THEN** Element Plus 主按钮与 Vant 主按钮为同一颜色

## ADDED Requirements

### Requirement: 组件样式 MUST NOT 硬编码主色

两端业务组件的 `.vue` / `.css` MUST NOT 直接写主色 hex（`#1989fa`、`#409eff`、`#3f6ef5` 等）；必须通过主题变量引用，允许写成 `var(--brand-from, #1f6feb)` 这种**带 fallback 的变量引用**。

#### Scenario: 主操作宫格使用变量
- **WHEN** 查看 `mobile/src/components/QuickActions.vue` 的主操作格
- **THEN** 背景为 `var(--van-primary-color, #1989fa)`、浅色底为 `var(--el-color-primary-light-9, #ecf5ff)`，不出现裸 `#1989fa`

#### Scenario: 工作台 hero 使用品牌渐变
- **WHEN** 查看 `mobile/src/views/Home.vue` 的 hero
- **THEN** 渐变为 `var(--brand-from, …)` → `var(--brand-to, …)`，与登录页同源

#### Scenario: 护栏拦住硬编码
- **WHEN** 有人在 `.vue` 中写 `background: #1989fa`
- **THEN** `make smoke-theme` 失败并指出文件与行号
