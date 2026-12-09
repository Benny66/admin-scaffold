## 1. 后端统计接口

- [x] 1.1 `services/dashboard_service.go`：`DashboardStat` + `GetTodaySummary()`，四项统计复用 `DayRange` 半开区间
- [x] 1.2 `controllers/dashboard.go`：`GetDashboardSummary` 走 `utils.Success/Fail`，不含 GORM
- [x] 1.3 `router/router.go` 注册 `protected.GET("/dashboard/summary")`，不挂权限中间件

## 2. 移动端组件与配置

- [x] 2.1 `config/workbench.js`：`workbenchStats` 四项 + `quickActions` 三条（`primary` 一条）
- [x] 2.2 `components/StatCards.vue`：2 列指标卡，`value` 为 null 显示「—」
- [x] 2.3 `components/QuickActions.vue`：4 列宫格，`primary` 实心高亮，空态文案
- [x] 2.4 `components/AppTabBar.vue`：`van-tabbar route`，按 `hasPermission` 过滤
- [x] 2.5 `stores/app.js` 补 `isAdmin` / `hasPermission`（权限数组为空放行），`api/index.js` 补四个接口

## 3. 页面与路由

- [x] 3.1 `views/Home.vue` 重写为三段式 + 统计降级 + `onActivated` 刷新
- [x] 3.2 `views/system/UserCreate.vue`：部门 `van-picker`（树拍平）、角色 popup 多选、成功回工作台
- [x] 3.3 `views/system/UserList.vue`：搜索 + 下拉刷新 + 触底加载，按 `total` 收尾
- [x] 3.4 `router/index.js` 注册两个业务路由并给一级页加 `meta.tabbar`
- [x] 3.5 `App.vue` 按 `route.meta.tabbar` 挂载 `AppTabBar`

## 4. 规范与护栏

- [x] 4.1 新增 `mobile/CLAUDE.md`：三段式、配置登记制、tabbar 规则、统计口径、选择器与列表范式、新增模块检查清单
- [x] 4.2 根 `AGENTS.md` 域规则指引补上 `mobile/CLAUDE.md`
- [x] 4.3 新增 `scripts/smoke-mobile-workbench.mjs`：三段式组件 / tabbar 归属 / `to` 与页面文件 / 权限码种子 / `primary` 唯一
- [x] 4.4 `Makefile`：`smoke-mobile` 串两个脚本，新增 `smoke-workbench` 单跑

## 5. 验收

- [x] 5.1 `cd backend && go build ./... && go vet ./... && go test ./...` 全绿
- [x] 5.2 `cd mobile && npm run lint && npm run build` 全绿
- [x] 5.3 `make smoke-mobile` 两个脚本全通过
- [x] 5.4 浏览器实测：登录 → 工作台三段 → 新增用户（部门/角色选择器）→ 提交回工作台且统计刷新 → 用户列表搜索
