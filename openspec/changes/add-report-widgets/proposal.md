## Why

报表页的重复劳动集中在一处：业务只关心「有几个指标、要画什么图」，却每次都要重写一遍指标卡的栅格、空态文案，以及 ECharts 的 `init / resize / dispose`。后者漏一行就是内存泄漏（SPA 里切页不销毁实例），多一份 import 就是几 MB 体积重复打包。

来源：`docs/基座可抽取能力-功能描述.md` P2-3。

## What Changes

- 新增 `frontend/src/components/MetricGrid.vue`：`items / cols / loading` 三个入参，指标卡栅格（1/2/4 列响应式）、`tone` 色调、全空时「暂不可用」占位。
- 新增 `frontend/src/components/ChartBox.vue`：`option / height / loading / empty / emptyText`，内部负责 `echarts.init`、`setOption(option, true)`（切换指标不叠加旧 series）、`ResizeObserver` + `window.resize` 重算、卸载 `dispose`、空态插槽。
- 新增 `scripts/smoke-report.mjs` + `make smoke-report`：把上述实现细节与「echarts 只允许 ChartBox 引用」「echarts 已登记 deps.yaml」变成可断言的静态契约。
- 新增依赖 `echarts`（`frontend/package.json` + `deps.yaml` 登记）。

## Capabilities

### New Capabilities
- `report-widgets`: 指标卡网格与图表容器的入参契约、占位态、尺寸与生命周期责任。

### Modified Capabilities
- （无）基座没有报表页，本变更只提供展示件。

## Impact

- 新增：`frontend/src/components/{MetricGrid,ChartBox}.vue`、`scripts/smoke-report.mjs`、`deps.yaml` 的 echarts 条目。
- 修改：`frontend/package.json`、`Makefile`、`docs/map.md`。
- 依赖：**新增 echarts ^5.6**（约 1MB gzip 前的库），已按依赖登记制写入 `deps.yaml` 并附理由。
- 风险：不做按需引入（未用 `echarts/core` 裁剪），首屏若直接进报表页会加载整包；基座没有报表页，暂不影响首页体积。若后续体积敏感，改造点在 ChartBox 内部，业务页无感。
