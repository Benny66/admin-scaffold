## 1. 组件

- [x] 1.1 `components/MetricGrid.vue`：`items / cols / loading`，CSS Grid 响应式（4 / 2 / 1 列）
- [x] 1.2 `MetricGrid` 占位态：空数组或全部值缺失 → 「暂不可用」；部分缺失 → `--`
- [x] 1.3 `MetricGrid` tone 白名单兜底（非法值回落 default）
- [x] 1.4 `components/ChartBox.vue`：`option / height / loading / empty / emptyText`，空态插槽
- [x] 1.5 `ChartBox` 生命周期：init → `setOption(option, true)` → ResizeObserver + window.resize → 卸载 dispose 并解绑
- [x] 1.6 `ChartBox` 从有数据切空态时销毁实例

## 2. 依赖登记

- [x] 2.1 `frontend` 安装 `echarts@^5.6`
- [x] 2.2 `deps.yaml` frontend 段登记 echarts 并写理由
- [x] 2.3 `make test` 的依赖护栏通过（登记项与 package.json 一致）

## 3. 校验

- [x] 3.1 `scripts/smoke-report.mjs`：MetricGrid 入参 / 占位态 / tone 兜底
- [x] 3.2 `smoke-report`：ChartBox 尺寸监听 / 卸载销毁 / notMerge / 空态加载态
- [x] 3.3 `smoke-report`：echarts 只允许 ChartBox 引用 + 依赖已登记
- [x] 3.4 `Makefile` 新增 `smoke-report`
- [x] 3.5 `make lint` 四端通过、`frontend npm run build` 通过
- [x] 3.6 负例实测：页面误引 echarts → 退出码 1；注释掉 `chart.dispose()` → 退出码 1；去掉 notMerge → 退出码 1（三例均已实测并复原）
- [ ] 4.4 人工验证：首个报表页接入后确认图能画、切指标不叠加、切页不泄漏（临时探针跑通但按验收证据契约不算证据，仍待业务页接入确认）
