# 变更状态

变更：fix-theme-consistency（主题色一致性）
mode: standard
档位: M（跨端但单主题模块，两端对称改动；场景 6 / 任务 15 / 实现 3 批）
形态: 桌面端 Web + 移动端 H5（Vue 3 + Element Plus / Vant 4）
技术栈: Go 1.26 + Vue 3 + Element Plus + Vant 4 + Vite
验收方式: make test / make lint / 两端 build / make smoke-theme / 浏览器实测像素与 CSS 变量
更新: 2026-12-10

## 已定口径

1. 「主色唯一真相」= `colorExtract.js` 的 `DEFAULT_PRIMARY`（`#1f6feb`）。无 logo、提取失败、异常三种情况都注入同一套默认主题，不再让各端退回各自的 CSS fallback（原 `brand-color-extract` 的「回退不注入」口径作废，本次 delta 已 MODIFIED）。
2. 主色在每个使用点只能以 `var(--变量, fallback)` 出现；fallback 允许存在（组件单独被复用时不至于无样式），但不得成为实际生效值。

## 推断口径（待确认）

1. PC 侧边栏深色 `#001529` 保持不动——视为「浅色内容区 + 深色导航」的常见组合，不算割裂；若用户认为侧边栏也要跟随主色，需另开变更。
2. 移动端品牌信息拉取从 `Login.vue`/`Home.vue` 收敛到 `App.vue`，登录页与工作台不再各自请求（接口是公开的，App 挂载即拉一次）。副作用是任何页面刷新都会触发一次 `system/info`，与 PC 的 `Layout.vue` 行为对齐。

## 闸门摘要（standard）

```
模式：standard
档位：M（场景 6 / 任务 15 / 预计 3 批）
已定口径：主色唯一真相 #1f6feb，回退统一注入默认主题；主色只允许 var(--x, fallback) 形态
推断口径（待确认）：侧边栏 #001529 不动；品牌信息拉取上收到 App.vue
范围：deriveThemeVars 派生 Vant 变量；新增 applyDefaultTheme；两端 store 三处回退改造；缓存版本升 v2；清 5 处硬编码主色；移动端拉取入口上收；mjs + Go 双护栏
非目标：不改侧边栏配色、不改 Vant/EP 语义色（成功/警告/危险）、不改业务页面布局
任务分解：colorExtract 两端（2）+ store 两端（2）+ 组件硬编码（5）+ 护栏（3）+ 验证（3）
风险与假设：Vant 4 的 --van-button-primary-background 指向 --van-primary-color，派生后按钮即跟随；老用户需清 v1 缓存，已用 BRAND_CACHE_VERSION=v2 自动失效
```

## 验收

结论：通过

- 构建：`make lint`（go vet + 三端 ESLint）退出码 0；`cd frontend && npm run build`、`cd mobile && npm run build` 均构建成功。
- 逻辑：`make test` 全绿；新增 `Test_ColorExtractDerivesVantVars`、`Test_StoreFallbackUsesDefaultTheme`，`applyDefaultTheme` 已列入必需导出；`make smoke-theme` 全项通过，且注入一条裸 `background: #1989fa` 的负例后按预期失败（已清理）。
- 交互/视觉（浏览器实测，真机像素取样 + 计算样式双证）：
  - 有品牌色（logo 提取 `#2170eb`）：PC 主按钮 `#2170eb`、链接 `#2170eb`、选中行底 `#e9f1fd`；移动端 hero 渐变 `rgb(33,112,235) → rgb(23,78,165)`、宫格主操作实心 `#2170eb`、普通图标 `#e9f1fd` 底 + `#2170eb` 字、tabbar 选中 `#2170eb`。
  - 无品牌色（logo 404 触发提取失败）：两端 `--el-color-primary` / `--van-primary-color` / `--brand-from` 同为 `#1f6feb`，移动端主按钮 `rgb(31,111,235)`。
  - 移动端直接刷新业务页（`/system/user/create`）后主题仍在，修复前该页变量为空、按钮退回 `#1989fa`。
- 遗留：`localStorage` 里 v1 缓存 key 不会被主动删除（不再被读取，仅占几十字节），未做清理逻辑。
