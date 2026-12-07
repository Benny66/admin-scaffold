# sidebar-menu-scroll Specification

## Purpose

TBD - created by archiving change fix-sidebar-menu-scroll. Update Purpose after archive.

## Requirements

### Requirement: 侧边栏菜单区在内容溢出时可完整滚动到底

侧边栏（`el-aside`）MUST 内部纵向划分为「固定 Logo 区 + 可滚动菜单区」两段，菜单区 MUST 为唯一的纵向滚动容器（`overflow-y: auto`），且 MUST 保证滚动范围覆盖全部已展开内容——滚动到底时，最后一个分组的最后一个叶子菜单项完整可见（不被裁切、不被 Logo 区或窗口底边遮挡）。

侧边栏外层 MUST NOT 以 `overflow: hidden` 裁掉超出视口高度的菜单内容；菜单区高度 MUST 由剩余空间决定（`flex: 1` + `min-height: 0` 一类写法），而非固定像素或内容自然高度。

#### Scenario: 多个子菜单同时展开后滚到最底部

- **WHEN** 用户展开所有分组，使菜单总高度明显超过侧边栏可视高度，并将菜单区滚动到最底部
- **THEN** 最后一个分组的最后一个菜单项完整出现在可视区域内，其文字与图标未被裁切

#### Scenario: 滚动只发生在菜单区，页面布局不动

- **WHEN** 用户在菜单区滚动
- **THEN** Logo 区、顶栏与右侧内容区位置不变，右侧内容区不随之滚动，浏览器窗口不出现整体纵向滚动条

#### Scenario: 菜单未溢出时不出现滚动条

- **WHEN** 菜单项较少、展开后总高度不超过侧边栏可视高度
- **THEN** 菜单区不显示纵向滚动条，菜单从上到下连续排列，无多余空白或跳动

#### Scenario: 侧边栏折叠态与展开/收起交互不受影响

- **WHEN** 用户点击顶栏折叠按钮切换侧边栏折叠态，或在展开态点击分组标题收起/展开该分组
- **THEN** 侧边栏宽度仍按原逻辑在 64px / 200px 间切换，分组的展开/收起动画与可点击区域保持原样，折叠态下无残留滚动条或内容错位

#### Scenario: 选中状态与当前路由高亮不变

- **WHEN** 用户点击某个叶子菜单项完成路由跳转，或直接刷新停留在某个子页面
- **THEN** 该菜单项仍按 Element Plus 原有逻辑高亮（`default-active` 与当前 `$route.path` 一致），分组标题的激活态与改动前一致，滚动位置不导致高亮失效
