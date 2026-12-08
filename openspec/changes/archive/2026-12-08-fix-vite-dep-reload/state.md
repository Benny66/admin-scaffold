# 变更状态

mode: fast
档位: S
形态: 前端构建配置（vite.config.js 单文件）
技术栈: Vue3 + Vite 5 + Element Plus 2（已在 main.js 全量注册）
验收方式: 冷启动后逐个首次访问各视图，vite 日志不得出现 `optimized dependencies changed. reloading`；`npm run build` / `make lint` 通过
更新: 2026-12-08

## 现象与根因

现象：dev 下第一次点某个没进过的菜单，页面会整页刷新一次。

根因（实测复现）：
1. `main.js` 已经 `app.use(ElementPlus)` + `import 'element-plus/dist/index.css'`，即**全量注册**；
2. 但 `vite.config.js` 仍挂着 `unplugin-vue-components` 的 `ElementPlusResolver`，它在**转换阶段**把 `<el-table>` 之类标签改写成 `element-plus/es/components/table/style/css` 这类深层导入；
3. 这类导入在源码里不存在，Vite 启动扫描看不到，等到首次访问该页面才被发现 →
   `new dependencies optimized: element-plus/es/components/...` → `optimized dependencies changed. reloading` → 整页刷新。

日志证据：`/tmp/wb-vite2.log`（清空 `node_modules/.vite` 后首次请求日志页/字典页即触发 reload）。

## 决策

**删掉冗余的按需解析**，只让全量注册生效：
- 移除 `Components({ resolvers: [ElementPlusResolver()] })`；
- `AutoImport` 只保留 `imports: ['vue','vue-router','pinia']`，去掉 `resolvers`。

依据（已核对，非推测）：
- 所有 `el-*` 组件由 `app.use(ElementPlus)` 全局注册，模板无需按需解析；
- 所有 `ElMessage` / `ElMessageBox` 使用点都有显式 `import { ... } from 'element-plus'`（8 个文件逐一确认），不依赖 AutoImport 的 resolver；
- 自定义组件（SearchCard / GuideTour / PageGuideButton）均为显式 import，不依赖 Components 插件的目录扫描。

不选「用 `optimizeDeps.include` 逐个补深层样式路径」：每新增一个用到新组件的页面就要补一条，属于会持续复发的补丁。

推断口径（待确认）：
1. 全量 CSS + 全量组件可能让首屏包体略涨 → 若后续对体积敏感，可改成 `optimizeDeps.include` 白名单方案（代价是每加新组件要维护清单）。

## 闸门

- 用户原话「我点击没点过的菜单都会刷新一下页面，这个交互不友好，需要修改，你直接做决策，修复好后推送到仓库」——已授权直接改并推送。
- 只改 `frontend/vite.config.js` 一个文件，不动业务代码。

## 进度

已实现 → 已验证 → 待归档。

实现（`frontend/vite.config.js` 单文件）：
- 删除 `Components` / `ElementPlusResolver` 两个 import 与 `Components({ resolvers: [...] })` 插件；
- `AutoImport` 只保留 `imports: ['vue','vue-router','pinia']`；
- 配置里加注释，说明为什么不许再挂 Element Plus 解析器，防止后来人加回去。

护栏（新增，防止回归）：
- `scripts/smoke-dev-no-reload.mjs` + `make smoke-dev`：
  ① 静态——配置里不得出现 `ElementPlusResolver` / `Components(`，`AutoImport` 不得带 `resolvers`；
  ② 运行时——清空 `node_modules/.vite` 冷启动 dev，依次首访 6 个视图模块，断言预构建清单（`_metadata.json`）里不出现 `element-plus/es/components/*` 深层条目、服务端日志无重优化。

## 验收（2026-12-08）

结论：**通过**。

- 构建（验官）：`frontend && npm run build` 退出码 0；`make lint`（go vet + 三端 eslint）退出码 0，无 error/warning。
- 逻辑（验官）：`make smoke-dev` 退出码 0，5 项检查全通过。
- 负例（验官）：临时把 `Components({resolvers:[ElementPlusResolver()]})` 加回配置后重跑 `make smoke-dev`，3 项红——静态两项报「仍出现 ElementPlusResolver / AutoImport 仍配置了 resolvers」，运行时一项报预构建清单出现 `element-plus/es/components/{base,dialog,button,form,form-item}/style/css`。恢复配置后全绿，说明护栏能真拦住回归。
- 交互（验官，浏览器实测）：清空 `node_modules/.vite` 冷启动 dev（`--port 5180`），在浏览器里登录后依次首访 部门 → 角色 → 权限 → 字典 → 操作日志（用户页为入口页），全过程中 `performance.timeOrigin` 恒定（`1796726393815`），即从未发生整页刷新；各页表格/表单/标签正常渲染。
- 视觉（验官）：操作日志页截图确认布局与样式完整（按钮、tab、表头、空态「暂无数据」均正常）。
- 体积：`element-plus` chunk 1,088.48 kB（改前 1,088.14 kB），差 0.34 kB，可忽略；未采纳「用 `optimizeDeps.include` 逐条补深层样式路径」的补丁式方案（每加一个组件都要补一条，必然复发）。
- 证据日志：`/tmp/workbuddy-fix-vite-dep-reload-smoke.log`（负例运行时日志）、`/tmp/wb-vite2.log`（修复前：`new dependencies optimized` + `reloading`）、`/tmp/wb-vite4.log`（修复后冷启动，无重优化）。

