## 1. 内容表与引擎状态

- [x] 1.1 `frontend/src/guide/flows.js`：导出 `GUIDE_VERSION = 1` 与 `GUIDE_FLOWS`，内置 `system-user` 流程（3 步：搜索区 / 新增按钮 / 表格），照文件头注释写清字段契约
- [x] 1.2 `frontend/src/guide/store.js`：模块级 reactive 单例（当前流程、步骤下标、已筛选步骤、锚点矩形）+ `guide_seen_<userId>_v<版本>` 读写，try/catch 退化为内存 Set
- [x] 1.3 `frontend/src/guide/useGuide.js`：`useGuide()` 暴露 `start/next/prev/stop/active`，实现权限双重过滤、缺锚点跳过、rAF 等待目标（3s 超时）、路由跳转

## 2. 渲染层

- [x] 2.1 `frontend/src/guide/GuideTour.vue`：遮罩挖洞 + 聚光灯描边 + 手指指示（随 placement 旋转）
- [x] 2.2 `frontend/src/guide/GuideTour.vue`：气泡定位与翻转避让、箭头、上一步/下一步/完成/跳过、进度 `n/m`、Esc 关闭、点遮罩前进
- [x] 2.3 `frontend/src/guide/GuideTour.vue`：滚动（捕获阶段）与 resize 重算位置，卸载时清理监听与剩余元素
- [x] 2.4 `frontend/src/guide/GuideTour.vue`：`auto` 流程的自动启动（登录后 + 路由就绪 + 未看过 + 有权限）
- [x] 2.5 `frontend/src/guide/PageGuideButton.vue`：顶栏「重看引导」，列出当前路由可用流程，无可用流程时不渲染

## 3. 接入基座

- [x] 3.1 `frontend/src/App.vue` 挂载唯一 `<GuideTour />`
- [x] 3.2 `frontend/src/layout/Layout.vue` 顶栏接入 `<PageGuideButton />`
- [x] 3.3 `frontend/src/views/system/user/index.vue` 给搜索区、新增按钮、表格加 `data-tour` 锚点（不改页面逻辑）

## 4. 校验与护栏

- [x] 4.1 `scripts/smoke-guide.mjs`：route → 页面文件映射（约定 + overrides）、target 存在性、kebab 唯一性、permission 登记；失败非 0 退出并列出问题
- [x] 4.2 `Makefile` 新增 `smoke-guide` 目标
- [x] 4.3 `backend/internal/guard/guide_flow_test.go`：流程 key 唯一、权限码 ⊆ `router.go`、`scripts/smoke-guide.mjs` 存在、`GUIDE_VERSION` 为数字

## 5. 验收

- [x] 5.1 `make test` 全绿（含新增 guide 护栏）
- [x] 5.2 `make lint` 通过（前端 ESLint）
- [x] 5.3 `node scripts/smoke-guide.mjs` 通过；故意改坏一个 target 时能报红
- [x] 5.4 `cd frontend && npm run build` 通过
- [x] 5.5 浏览器手测：首登自动弹出、逐步走完、重看按钮（2026-12-08 实测，证据 /tmp/workbuddy-admin-scaffold-guide-verify.log）
- [ ] 5.6 浏览器补充手测：Esc 关闭、≤375px 超窄视口气泡不出界（本轮未执行）
