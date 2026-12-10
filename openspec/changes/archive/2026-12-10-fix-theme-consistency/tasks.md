## 1. 主题变量族

- [x] 1.1 `frontend/src/utils/colorExtract.js`：`deriveThemeVars` 增 `--van-blue`、`--van-primary-color`；新增导出 `applyDefaultTheme()`
- [x] 1.2 同步 `mobile/src/utils/colorExtract.js`（两端必须逐字节一致，`make test` 会校验）
- [x] 1.3 两端 `stores/app.js` 的 `applyBrandTheme`：无 logo / 提取失败 / 异常三处改为 `applyDefaultTheme()`；`BRAND_CACHE_VERSION` 升 `v2`（否则老缓存只注入旧变量族）
- [x] 1.4 移动端 `App.vue` 统一拉取品牌信息，移除 `Login.vue` / `Home.vue` 的重复调用（业务页不经过 Home，只在 Home 请求会导致这些页面刷新后主题变量为空）

## 2. 清理硬编码主色

- [x] 2.1 `mobile/src/components/QuickActions.vue`：`#1989fa` / `#ecf5ff` 换成 `var(--van-primary-color, …)` / `var(--el-color-primary-light-9, …)`
- [x] 2.2 `mobile/src/views/Home.vue`：hero 渐变改用 `var(--brand-from, …)` / `var(--brand-to, …)`
- [x] 2.3 两端 `Login.vue`：渐变 fallback 起点统一 `#1f6feb`
- [x] 2.4 `frontend/src/guide/GuideTour.vue`：`--el-color-primary` 的 fallback `#409eff` → `#1f6feb`
- [x] 2.5 `frontend/src/views/system/dict/index.vue`：选中行高亮 `#ecf5ff !important` → `var(--el-color-primary-light-9, #ecf5ff) !important`

## 3. 护栏

- [x] 3.1 新增 `scripts/smoke-theme-consistency.mjs`：拦裸主色 hex、校验 Vant 变量已派生、两端 colorExtract 字节一致
- [x] 3.2 `Makefile` 增 `smoke-theme` 并加入 `.PHONY`
- [x] 3.3 `backend/internal/guard/color_extract_test.go` 增 `Test_ColorExtractDerivesVantVars`、`Test_StoreFallbackUsesDefaultTheme`，并把 `applyDefaultTheme` 列入必需导出

## 4. 验证

- [x] 4.1 `make test`（color_extract 护栏 + brand_config）、`make lint` 四端全绿
- [x] 4.2 `make smoke-theme` 通过；写入一个裸 `#1989fa` 的负例应报错（已实测报错并清理）
- [x] 4.3 浏览器实测：PC 与移动端主按钮、标签、tabbar、登录渐变同色；换 logo 后同步变色
- [x] 4.4 浏览器实测：无品牌色（logo 404）时两端统一回退 `#1f6feb`，移动端业务页直接刷新仍保持主题
