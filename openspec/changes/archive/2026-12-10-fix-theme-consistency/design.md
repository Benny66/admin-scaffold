## Context

主题能力现状：`frontend/src/utils/colorExtract.js` 与 `mobile/src/utils/colorExtract.js` 是两份逐字节相同的文件（`internal/guard/color_extract_test.go` 强制），从 logo 提取主色后 `deriveThemeVars` 派生 `--el-color-primary*`、`--brand-from/to`、`--brand-scrim-*` 并注入 `:root`。

Vant 4 的主色链是 `--van-primary-color: var(--van-blue)`，所有组件（button primary、tag、checkbox、switch、tabbar 选中）都消费这两个变量；Element Plus 消费 `--el-color-primary*`。两份变量族此前只注入了一半。

## Goals / Non-Goals

**Goals:**

- 同一个品牌色只存在于一个地方（`deriveThemeVars`），按钮、标签、开关、tabbar、渐变全部由它驱动。
- 无 logo 这一默认配置下，PC 与移动端也是同一个主色，不再出现 `#409eff` / `#1f6feb` / `#1989fa` 三个蓝。
- 用静态护栏挡住「下次又有人手写主色」。

**Non-Goals:**

- 不改 Vant / Element Plus 的组件源码或用 `:deep()` 逐个覆盖按钮样式。
- 不做浅色/深色双主题，也不改侧边栏 `#001529` 深色导航（深色导航 + 品牌色按钮是常见组合，不是本次的割裂点）。
- 不引入 CSS 变量构建期注入工具（如 postcss 变量替换），保持运行时注入。
- 不动 miniapp（uniap 无 logo 主题提取逻辑，本轮不扩）。

## Decisions

**D1 注入 `--van-blue` 与 `--van-primary-color`，而不是给每个 Vant 组件写样式覆盖。**
`--van-primary-color` 默认指向 `var(--van-blue)`，且 `--van-button-primary-background` 也指向 `--van-primary-color`。在 `:root` 内联注入这两个变量，Vant 全组件自动跟随，零组件级改动。写 `:deep(.van-button--primary)` 覆盖会随 Vant 升级漂移，且要覆盖十几个组件。

**D2 回退从「清空」改为「注入默认主题」。**
这是对既有规格的有意修订。原口径的收益是「默认观感逐像素不变」，但代价正是用户本次报的割裂：三处蓝各写各的。统一注入后 `DEFAULT_PRIMARY` 成为唯一真相，且与登录页 fallback 一致。保留 `clearThemeVars` 导出（供将来卸载主题用），但 `applyBrandTheme` 不再调用它。

**D3 默认主色取 `#1f6feb` 而不是 `#409eff` / `#1989fa`。**
`#1f6feb` 是基座已有的 `DEFAULT_PRIMARY`，也是两端登录页渐变的 fallback 起点（移动端原为 `#1989fa`，一并改成 `#1f6feb`）。两个候选默认里选它，是因为它已被写入 spec 与两处渐变，改动面最小。代价：PC 主按钮默认从 EP 的 `#409eff` 变深一点，属预期内。

**D4 组件里的主色一律写成 `var(--x, #hex)` 形式。**
允许保留 fallback，是为了「主题脚本还没跑完时也不闪白」。护栏只拦「裸 hex」，放行「变量 + fallback」，这样既不牺牲健壮性，也不会回到硬编码。

**D5 护栏用「同一行是否出现 `var(--`」判断，不做 CSS 解析。**
项目没有 CSS AST 依赖（且 AGENTS.md 第 2 节要求新依赖登记）。逐行扫描 + 主色清单足够拦住实际写法：裸 hex 必然独占属性值，而 fallback 一定与 `var(--` 同行。

## Risks / Trade-offs

- **默认观感变化**：无 logo 时 PC 按钮由 `#409eff` 变 `#1f6feb`、移动端由 `#1989fa` 变 `#1f6feb`。这是本次目的，但会让老项目的截图对比显示差异，需在变更说明里写清。
- **Vant 覆盖不全**：少数 Vant 组件可能引用 `--van-blue-light-*` 之类的派生色（项目当前未用到）。若后续出现，按同一模式补派生即可，不影响本次结论。
- **护栏误报**：未来若有人写 `rgb(25, 137, 250)` 这类等价表示，行扫描拦不住。可后续把 rgb 形式加进清单。
- **两端文件必须逐字节相同**：改色值时要同步另一端，靠 `make test` 的 color_extract 护栏兜底。
