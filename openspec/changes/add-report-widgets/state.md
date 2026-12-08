# 变更状态

mode: standard
档位: S
形态: 前端展示件（指标卡 + 图表容器）+ 依赖登记 + 静态 smoke
技术栈: Vue3 + Element Plus + echarts 5.6；校验脚本用 node（静态断言）
验收方式: make smoke-report / make test（含依赖护栏）/ make lint / frontend npm run build
更新: 2026-12-08

## 口径

已定口径（来源：`docs/基座可抽取能力-功能描述.md` P2-3）：
1. `MetricGrid`：`items / cols / loading`，全空值走「暂不可用」占位，tone 走白名单。
2. `ChartBox`：`option / height / loading / empty`，负责 init / notMerge / 容器尺寸监听 / 卸载销毁。
3. echarts 只允许 `components/ChartBox.vue` import，且在 `deps.yaml` 登记。

推断口径（待确认）：
1. 基座没有报表页，组件暂无消费方；验收改为静态契约 + 负例实测，人工跑图单列 tasks 4.4 → 若要求「必须有一个能打开的报表页」，需另建页面 + 后端接口 + 权限码（属于业务模块，不建议塞进基座）。
2. echarts 采用全量引入（`import * as echarts from 'echarts'`），未做 `echarts/core` 按需裁剪 → 若对首屏体积敏感，改造点在 ChartBox 内部，业务页无感。
3. `MetricGrid` 的 tone 白名单为 default/success/warning/danger/info 五档 → 若设计稿有更多语义色，需同步 TONES 与样式。
4. `Paginate` 式的「分页上限 500」不属于本变更，仅记录：`ChartBox` 不做虚拟滚动，超大数据量应由后端聚合。

## 闸门

- 用户原话「按照 docs/基座可抽取能力-功能描述.md 来开发」，文档固定契约，视为蓝图预授权。
- 新增依赖 echarts 已按依赖登记制写入 `deps.yaml`（根宪法第 2 条）。

## 进度

单批完成：两个组件 + `scripts/smoke-report.mjs`（9 个断言）+ `make smoke-report` + 依赖登记 + 3 个负例实测。

## 验收（2026-12-08）

结论：**通过（含待人工确认）**

- 构建：`frontend npm run build` 通过；`make lint` 四端通过
- 逻辑：`make smoke-report` 9 条断言（占位态、tone 白名单、ResizeObserver、dispose、notMerge、echarts 单点引用、依赖登记）；三处负例实测会红（页面误引 echarts、注释掉 dispose、去掉 notMerge）
- 交互：**无合规证据**。曾用临时探针页（frontend/__widgets_probe.html）实跑，观察结果与 spec 一致（4 卡渲染、非法 tone 回落 default、全空值→「暂不可用」、容器 600→240 canvas 同步、切 series 不叠加、空态 canvas 0、unmount 后 DOM 清空、重挂恢复 600），但按验收证据契约「临时注入、跑完删除的调试钩子不作为证据」，该记录仅作参考，已删除探针文件
- 视觉：/tmp/wb-shots/widgets-probe.png（同上，仅参考）

待人工确认：
1. 首个业务报表页接入后确认图能画、切指标不叠加、切页不泄漏（tasks 4.4）

