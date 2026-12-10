# Spec: brand-color-extract

## Purpose

从 logo 图片提取主色并派生全站主题变量族的能力：Canvas 像素采样、色相分桶取众数、饱和度/亮度过滤、Element Plus 与 Vant 双体系变量派生、localStorage 缓存、失败回退统一默认主题。目标是「换一张 logo，两端所有主色落点一起变」，不允许任何一处颜色脱离主题变量独立存在。

## Requirements

### Requirement: 从 logo 提取主色

系统 MUST 提供前端工具函数 `extractDominantColor(logoUrl)`，通过 Canvas 读取 logo 像素并提取主色。提取算法 MUST 满足：
- 将 logo 缩放到 ≤ 64×64 的 canvas 上降低计算量。
- 遍历像素时 MUST 跳过透明像素（alpha < 128）。
- 像素转 HSL 后 MUST 跳过低饱和度（S < 0.15）、极暗（L < 0.1）与极亮（L > 0.9）的像素，避免把白/灰/黑当作品牌色。
- 剩余像素按色相分桶（每 10° 一桶，共 36 桶），取像素数最多的桶，桶内 RGB 平均作为主色。
- 所有像素都被跳过时 MUST 返回 null，表示提取失败。
- logo 图片加载失败时 MUST 返回 null。

#### Scenario: 提取到主色

- **WHEN** logo 图片可正常加载且含非透明、非灰像素
- **THEN** 返回主色的 hex 字符串（如 `#3b82f6`）

#### Scenario: 透明背景 logo

- **WHEN** logo 是透明背景 PNG，主体仅占少量像素
- **THEN** 透明像素被跳过，从主体像素中提取主色，不把透明背景色算入

#### Scenario: 纯灰 logo

- **WHEN** logo 仅含灰/白/黑像素（所有像素饱和度 < 0.15）
- **THEN** 返回 null

#### Scenario: logo 加载失败

- **WHEN** logo URL 指向不存在的文件
- **THEN** 返回 null，不抛异常

### Requirement: 派生 Element Plus 主题变量族

`deriveThemeVars` MUST 派生 Element Plus 的 `--el-color-primary` 及其 light/dark 变体与 `--brand-*`；并 MUST 同时派生 Vant 的主色变量 `--van-blue` 与 `--van-primary-color`，取值均为主色——移动端 Vant 组件的按钮、标签、开关、tabbar 选中态最终都读这两个变量，只派生 Element Plus 一侧会让移动端停留在 `#1989fa`。

#### Scenario: 品牌色变化后 Vant 组件跟随
- **WHEN** 从 logo 提取到主色 `#c0392b` 并注入
- **THEN** `van-button[type=primary]` 背景、`van-tag`、`van-checkbox` 选中框、`van-switch` 打开态、`van-tabbar` 选中项均为 `#c0392b`，不再是 `#1989fa`

#### Scenario: 品牌色与 Element Plus 一致
- **WHEN** 同一主色注入后对比 PC 与移动端
- **THEN** Element Plus 主按钮与 Vant 主按钮为同一颜色

### Requirement: 注入主题变量到 :root

系统 MUST 提供函数 `applyThemeVars(vars)`，将 `deriveThemeVars` 的输出通过 `document.documentElement.style.setProperty` 注入到 `:root`，使 Element Plus 全站组件跟随变化。注入由 store 的 `applyBrandTheme` 在 `fetchSystemInfo` 内部触发。

系统 MUST 同时提供函数 `clearThemeVars()`，用 `document.documentElement.style.removeProperty` 撤销已注入的全部变量。其键集合 MUST 从 `deriveThemeVars` 现场取得，不得另维护一份常量清单（避免与派生输出漂移）。

#### Scenario: 全站按钮变色

- **WHEN** 主色被注入 `:root`
- **THEN** Element Plus 按钮的默认色、链接色、选中态色跟随主色变化

#### Scenario: 登录页渐变跟随主色

- **WHEN** `--brand-from` 与 `--brand-to` 被注入
- **THEN** 登录页左栏渐变背景使用这两个变量值

### Requirement: 提取结果按 logo URL 缓存

系统 MUST 将提取结果缓存到 localStorage，缓存 key MUST 包含 logo URL（或其哈希），使得更换 logo 后缓存自动失效并重新提取。

缓存 key MUST 同时包含结构版本号，使得 `deriveThemeVars` 的输出结构或算法变化后旧缓存整体失效。

#### Scenario: 首次提取后缓存

- **WHEN** 首次对某 logo URL 提取主色
- **THEN** 提取完成后结果写入 localStorage

#### Scenario: 二次加载命中缓存

- **WHEN** 同一 logo URL 再次加载
- **THEN** 直接从 localStorage 读取缓存结果，不重复执行 Canvas 提取

#### Scenario: 换 logo 后缓存失效

- **WHEN** logo URL 变化（配置改了 logo 文件名）
- **THEN** localStorage 旧 key 未命中，重新执行 Canvas 提取并写入新 key

#### Scenario: 缓存读写不可用时降级

- **WHEN** localStorage 被禁用（无痕模式）或已写满
- **THEN** 读写异常被静默吞掉，改为每次重新提取，主题注入不受影响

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

### Requirement: 桌面端与移动端共享提取逻辑

`frontend/src/utils/colorExtract.js` 与 `mobile/src/utils/colorExtract.js` MUST 内容逐字节相同，提供相同的导出接口（`extractDominantColor`、`deriveThemeVars`、`applyThemeVars`、`clearThemeVars`、`DEFAULT_PRIMARY`、`DEFAULT_BRAND_TO`），两端 store 的 `applyBrandTheme` action 行为一致。

该一致性 MUST 由 `backend/internal/guard/color_extract_test.go` 编译成会失败的静态检查：不仅比对导出集合，还 MUST 比对两端文件是否逐字节相同，以挡住「只改了一端算法」的漂移。

#### Scenario: 两端接口一致

- **WHEN** 对比两端 colorExtract 模块的导出签名
- **THEN** 函数名与参数签名完全一致

#### Scenario: 一端算法被单独修改

- **WHEN** 只修改了 `frontend/src/utils/colorExtract.js` 而未同步 `mobile/src/utils/colorExtract.js`
- **THEN** `make test` 中的 guard 测试失败并指出两端文件内容不一致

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

### Requirement: 侧边栏 MUST 跟随品牌深色阶

桌面端侧边栏底色 MUST 取自注入的品牌深色变量 `--brand-to`（fallback `#0d3b8c`），MUST NOT 使用固定深色 `#001529`。

选中项 MUST 同时有可辨认的视觉标记与主色关系：文字保持白色、底色为半透明白、左侧 3px 竖条取 `--el-color-primary`。hover 底色 MUST 为半透明白，不得沿用 Element Plus 默认的浅蓝 `#ecf5ff`（在深色底上会闪白）。

#### Scenario: 换 logo 后侧边栏同步变色

- **WHEN** 上传新 logo 并刷新页面，品牌色被重新提取
- **THEN** 侧边栏底色随 `--brand-to` 变化，不再是固定死黑；选中项竖条随 `--el-color-primary` 变化

#### Scenario: 无品牌色时侧边栏回退

- **WHEN** logo 缺失或提取失败，主题回退默认 `#1f6feb` / `#0d3b8c`
- **THEN** 侧边栏为默认主题派生的 `--brand-to`（`#164ea5`），与内容区主色 `#1f6feb` 同源

#### Scenario: 护栏拦住回退

- **WHEN** 有人把侧边栏底色改回 `#001529` 或去掉 `--brand-to`
- **THEN** `make smoke-theme` 失败并指出原因
