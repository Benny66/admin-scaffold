# Tasks: fix-sidebar-menu-scroll

> 目标文件唯一：`frontend/src/layout/Layout.vue`。缺陷链路已定位在样式层——
> `.aside` 声明了 `overflow: hidden`，而 `.menu` 无高度约束会按内容自然撑高，
> 超出 `el-aside` 视口高度的部分被直接裁掉，既不出现滚动条也无法滚到底。
> 修复方向：`el-aside` 内改为「固定 Logo 区 + 可滚动菜单区」的纵向 flex 结构，
> 菜单区独占滚动；不改组件结构、不改展开/收起与路由逻辑、不改选中态着色。

## 1. 修复滚动链路

- [x] 1.1 `frontend/src/layout/Layout.vue`：`.aside` 改为纵向 flex（`display: flex; flex-direction: column`）
      并去掉纵向 `overflow: hidden`；`.logo` 加 `flex: 0 0 60px`（不参与伸缩，保持顶栏对齐）；
      `.menu` 加 `flex: 1 1 auto; min-height: 0; overflow-y: auto; overflow-x: hidden`——
      `min-height: 0` 是 flex 子项能真正收缩并触发内部滚动的关键，缺了它菜单仍会撑破容器
- [x] 1.2 `frontend/src/layout/Layout.vue`：折叠态回归——`:collapse` 会切换 64px 宽度与 tooltip 弹出层，
      确认折叠态下菜单区无残留滚动条、无内容截断；若出现滚动条占位导致的 1-2px 抖动，
      用滚动条宽度补偿修正（不改动 `el-menu` 的 `:collapse` 绑定逻辑）
- [x] 1.3 `frontend/src/layout/Layout.vue`：深色主题下滚动条可辨识——为 `.menu` 补 `::-webkit-scrollbar`
      细滚动条样式（宽 6px、滑块半透明浅色、轨道透明），避免默认浅色滚动条在 `#001529` 背景上刺眼；
      不引入新依赖，不影响右侧内容区等其它区域的滚动条

## 2. 验证

- [x] 2.1 `cd frontend && npm run build` 通过且产物无新增告警；`make lint` 通过（含 `eslint-rules/menu-group.js` 根路由结构校验）
- [x] 2.2 浏览器实测（视口高度压到 600px 以下，展开全部 5 个分组）：滚到菜单区最底部时最后一个叶子菜单项完整可见；
      滚动只发生在菜单区，Logo 区/顶栏/右侧内容区不随滚动位移，窗口无整体纵向滚动条；菜单未溢出时不出现滚动条
- [x] 2.3 浏览器实测回归：分组展开/收起正常、折叠按钮切换 64px/200px 正常、点击叶子菜单跳转后该项仍高亮、
      直接刷新停留在子页面时高亮正确
