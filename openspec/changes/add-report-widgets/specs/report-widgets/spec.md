## ADDED Requirements

### Requirement: 指标卡网格契约

`MetricGrid` MUST 接受 `items: [{ label, value, unit?, hint?, tone? }]`、`cols`（默认 4）、`loading`。`tone` MUST 只认 `default | success | warning | danger | info`，非法值 MUST 回落 `default`，MUST NOT 让未知 tone 产生无样式的卡片。

#### Scenario: 正常渲染
- **WHEN** 传入 4 个 item、`cols=4`
- **THEN** 一行 4 张卡，显示 label、数值、可选单位与提示语

#### Scenario: 非法 tone
- **WHEN** 某 item 的 `tone` 写成 `"primary"`
- **THEN** 该卡按 `default` 渲染，不抛错、不出现空 class

### Requirement: 指标卡占位态

`items` 为空、或**所有** item 的 `value` 都是 `null` / `undefined` / 空串时，`MetricGrid` MUST 显示「暂不可用」占位，MUST NOT 渲染一排 `--`。部分有值时应正常渲染，缺值项显示 `--`。

#### Scenario: 数据源整体不可用
- **WHEN** items 里所有 value 都是 null
- **THEN** 只显示「暂不可用」占位

#### Scenario: 部分缺值
- **WHEN** 4 项里 1 项 value 为 null
- **THEN** 该卡显示 `--`，其余正常

### Requirement: 图表容器生命周期

`ChartBox` MUST 在挂载后 `echarts.init`，MUST 用 `setOption(option, true)`（notMerge）更新，MUST 在卸载时 `dispose` 并移除 resize 监听。尺寸变化 MUST 由 `ResizeObserver` 监听容器（`window.resize` 仅作兜底），以保证侧栏折叠、抽屉打开等场景图不塌。

#### Scenario: 切换指标
- **WHEN** 同一实例先渲染 3 条 series，再传入 1 条 series 的 option
- **THEN** 只剩 1 条 series（旧的被清掉，不叠加）

#### Scenario: 离开页面
- **WHEN** 组件卸载
- **THEN** 实例被 dispose、`ResizeObserver` 断开、`window.resize` 监听被移除

#### Scenario: 容器尺寸变化但窗口不变
- **WHEN** 侧栏折叠导致图表容器宽度变化（window 未 resize）
- **THEN** 图表按新宽度重排

### Requirement: 图表容器空态与加载态

`ChartBox` MUST 支持 `empty`（外部显式判定）与「option 无内容」两种空态，MUST 支持 `loading`；从有数据切到空态时 MUST 销毁实例，避免透明 canvas 盖住占位文案。

#### Scenario: 先有数据后为空
- **WHEN** `empty` 由 false 变 true
- **THEN** 实例被销毁，占位文案可见

### Requirement: echarts 单点引用与依赖登记

`echarts` MUST 只在 `components/ChartBox.vue` 中被 import，其他页面 MUST 通过 `<ChartBox>` 使用；`echarts` MUST 登记在 `deps.yaml` 且真实存在于 `frontend/package.json` 的 dependencies。

#### Scenario: 报表页直接引 echarts
- **WHEN** 某个 `views/**` 文件写了 `import * as echarts from 'echarts'`
- **THEN** `make smoke-report` 失败并列出该文件

#### Scenario: 装了没登记
- **WHEN** `package.json` 有 echarts 但 `deps.yaml` 缺条目
- **THEN** `make smoke-report` 失败（同时 `make test` 的依赖护栏也会红）
