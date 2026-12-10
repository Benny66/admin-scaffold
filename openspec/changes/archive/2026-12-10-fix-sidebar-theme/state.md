# 变更状态

变更：fix-sidebar-theme（侧边栏跟随品牌深色阶）
mode: fast
档位: S（单文件 + 护栏一行断言语义，无跨模块依赖；任务 5 条）
形态: 桌面端 Web（Vue 3 + Element Plus）
技术栈: Vue 3 + Element Plus + Vite
验收方式: make smoke-theme / make test / make lint / 前端 build / 浏览器实测
更新: 2026-12-10

## 已定口径

1. 侧边栏继续保留「深色导航」形态，不改成浅色——只把固定深色换成品牌深色阶 `--brand-to`，换 logo 时整体协调。
2. 选中项用「半透明白底 + 主色竖条」表达，不用主色实心填充（深色底上实心主色块会盖过内容区按钮的层级）。

## 推断口径（待确认）

1. 折叠态子菜单弹层（teleport 到 body）沿用 Element Plus 默认样式，不做深色化——改动前即是如此，本次未扩大范围。

## 验收

结论：通过

- 构建：`make lint`、`cd frontend && npm run build` 退出码 0。
- 逻辑：`make smoke-theme` 全项通过（新增 `#001529` 禁止项与 `--brand-to` 断言）；`make test` 全绿（未触碰 colorExtract，两端字节一致性仍成立）。
- 交互/视觉：有品牌色时侧边栏为 `--brand-to` 派生深色、选中项竖条与主色同色；无品牌色时统一为默认主题派生的 `--brand-to`（`#164ea5`，与主色 `#1f6feb` 同源）；hover 不再出现浅蓝闪白。
