## Context

基座前端只有 Element Plus，没有图表库，也没有报表页。P2-3 要交付的是「展示件」：业务报表页只传数据。没有业务页可挂，所以验收方式与前三项不同——不能靠「跑一个页面」，只能把必须成立的实现细节固化成静态契约。

已有同类传统：`scripts/smoke-guide.mjs` 就是静态校验（route → 文件映射、锚点存在性），证明「内容表改了但页面没加锚点」会红。

## Goals / Non-Goals

**Goals:**
- 指标卡与图表容器各一个组件，入参收敛到「数据 + 状态」，不暴露布局细节。
- 把 ECharts 的三件易漏事（notMerge、容器尺寸监听、卸载销毁）写进组件，业务页无法漏。
- echarts 只引一次，且依赖登记制不留空档。

**Non-Goals:**
- 不做主题系统（跟随 Element Plus CSS 变量即可）。
- 不做按需引入 / 按需打包（`echarts/core` + 手工 register）：基座没有报表页，先把能力与口径立住；体积改造点限定在 ChartBox 内部。
- 不做 SSR 兼容（SPA + uniapp 都不需要）。
- 不新增报表页面与后端报表接口。

## Decisions

### D1：`MetricGrid` 用 CSS Grid + CSS 变量，不用 `el-row/el-col`

`el-col` 的 `:span` 需要算 `24 / cols`，cols=5 时除不尽。CSS Grid 的 `repeat(var(--metric-cols), minmax(0,1fr))` 任意列数都对，且响应式只需两条 media query。

### D2：占位态用「全部值都缺失」判定，而不是「items 为空」

真实场景里接口失败时往往仍返回结构（4 个指标、value 全 null）。只判空数组会让页面上出现一排 `--`，看起来像「数据都是 0」。所以 `allMissing` 优先于逐项渲染。

### D3：`tone` 走白名单常量

`class="metric--${tone}"` 直接把入参拼进 class，写错就静默无样式。用 `TONES.includes(tone) ? tone : 'default'` 兜底，并让 smoke 断言这段逻辑存在。

### D4：ChartBox 同时监听 ResizeObserver 与 window.resize

只看 `window.resize` 会漏掉「侧栏折叠 / 抽屉打开 / tab 切换」这类容器变化；只用 ResizeObserver 则在老浏览器缺失。两者并存，卸载时都清理。

### D5：`setOption(option, true)`

不加 notMerge 时，从「3 条 series」切到「1 条」会留下两条幽灵曲线，是报表页最常见的 bug。强制 notMerge 后业务不用再关心旧状态。

### D6：`empty` 由外部传入 + 内部兜底判空

外部知道「接口是否成功」，内部能判「option 有没有内容」，两者都可能触发空态。外部置 empty 时必须销毁实例，否则透明 canvas 会盖住 `el-empty` 的点击区域。

### D7：验收用静态 smoke 而不是组件测试

引入 vitest + jsdom 只为一个组件，性价比低（且要动 vitest 依赖登记）。静态断言能覆盖「有没有监听、有没有 dispose、有没有 notMerge」这些真正会退化的点，成本几乎为零。真正跑图仍需人工（tasks 中列出）。

## Risks / Trade-offs

- **R1 组件暂无消费方**：基座没有报表页，组件是「能力先行」。静态 smoke 保证实现细节不退化，但「真的能画出来」需要人工或首个业务报表页验证（tasks 4.4）。
- **R2 echarts 全量引入**：`import * as echarts from 'echarts'` 约 1MB（gzip 后 ~330KB）。基座首页不引报表页，暂不进入首屏；若后续要瘦身，改造点在 ChartBox 内部（换 `echarts/core` + 按需 register），业务页无感。
- **R3 静态断言可能「写得像但跑不对」**：例如监听了 resize 却没调 `chart.resize()`。已额外断言 `chart.resize()` 与 `echarts.init` 的存在，仍非等价于运行验证，故保留人工项。
- **R4 新增依赖改变构建产物**：`frontend` 打包体积增加，已登记 `deps.yaml` 并在 proposal 的 Impact 中写明。
