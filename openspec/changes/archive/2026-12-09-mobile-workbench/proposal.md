## Why

移动端基座过去只有一个「欢迎 + 两行 van-cell」的 Home 页：加完业务模块后，登录进来既看不到任何数据，也没有业务入口，用户得先点「我的」再自己找。结果每个项目都要重做一次落地页——没有统计数据就写「暂无数据」，没有入口就把菜单堆到「我的」里，最后底部导航越长越乱。

基座真正缺的不是某一个页面，而是一条**约定**：加完业务之后，登录落地页长什么样、入口挂哪儿、导航放几个、统计口径谁定。这次把这条约定写进宪法（`mobile/CLAUDE.md`）并用护栏钉住，同时给出一个可运行的样板（工作台 + 用户新增/列表）。

## What Changes

- 后端新增 `GET /api/dashboard/summary`：返回今日新增用户、用户总数、今日登录、今日操作四项统计，口径为服务器时区自然日半开区间。
- 移动端 `Home.vue` 重写为工作台三段式：品牌欢迎条 → 今日统计 → 快捷操作宫格；底部导航按 `route.meta.tabbar` 显示。
- 新增三个展示组件 `StatCards` / `QuickActions` / `AppTabBar`，业务差异全部收敛到 `src/config/workbench.js`（唯一登记点）。
- 新增 `views/system/UserCreate.vue`（部门树选择器 + 角色多选）与 `views/system/UserList.vue`（搜索 + 下拉刷新 + 触底加载），让快捷操作有真实落点，同时作为移动端表单/列表范例。
- 新增 `mobile/CLAUDE.md` 域宪法；根 `AGENTS.md` 的域规则指引补上移动端。
- 新增护栏 `scripts/smoke-mobile-workbench.mjs`，挂进 `make smoke-mobile`（另设 `make smoke-workbench`）。

## Capabilities

### New Capabilities

- `mobile-workbench`: 移动端登录落地页的三段式结构、配置登记制、底部导航归属规则、工作台统计接口口径，以及保证「加完业务就能在落地页用上」的静态契约。

### Modified Capabilities

- 无（`lookup-fields` 与多端统一口径保持不变，本次只是在新页面上复用）

## Impact

- 后端：`services/dashboard_service.go`、`controllers/dashboard.go`、`router/router.go`（新增一条 protected 路由）。
- 移动端：`views/Home.vue`、`views/system/{UserCreate,UserList}.vue`、`components/{StatCards,QuickActions,AppTabBar}.vue`、`config/workbench.js`、`router/index.js`、`App.vue`、`stores/app.js`、`api/index.js`。
- 规范与工具：新增 `mobile/CLAUDE.md`、`scripts/smoke-mobile-workbench.mjs`；改 `AGENTS.md`、`Makefile`。
- 不影响 PC 端与小程序的既有行为；统计接口不接权限码（登录即可读系统级汇总），单项展示由前端按权限码过滤。
