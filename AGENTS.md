# AGENTS.md — AI 开发规范（宪法）

本文件是 AI 在本仓库中生成、修改代码时必须遵守的**通用硬性约束**。违反以下规则的代码视为不合格。

> **域专属规则就近放置**：后端规则见 [`backend/CLAUDE.md`](backend/CLAUDE.md)，前端规则见 [`frontend/CLAUDE.md`](frontend/CLAUDE.md)，移动端规则见 [`mobile/CLAUDE.md`](mobile/CLAUDE.md)。AI 在哪个目录干活，就优先读哪份域宪法，本文件只放跨端通用铁律。

***

## 1. 多端统一

- 状态管理目录 MUST 统一为 `stores/`（禁止 `store/` 单复数混用）。

- 路径别名 `@` 指向 `src/`（前端、移动端与小程序端一致）。

- 字段 JSON tag 统一 snake\_case（如 `real_name`、`created_at`）。

- 小程序端页面目录为 `pages/`（uniapp `pages.json` 硬约定，不强求与前端 `views/` 一致）。

## 2. 依赖登记制

新增依赖 MUST 登记到根 [`deps.yaml`](deps.yaml) 并附一句理由，而非仅 `go get` / `npm install`。登记制由 `internal/guard/` 的依赖护栏测试强制：清单里的直接依赖未登记、或登记项不存在于清单，`make test` 都会失败。

- 判据提示（非硬禁）：优先选择**可跨项目复用的通用依赖**（如 excelize 做导入导出、echarts 做图表、qrcode 做二维码），业务专属逻辑不进基座。

- 具体项目若要引入这些通用库，只需在 `deps.yaml` 登记即可，不存在「禁止引入」清单。

详细说明见 [`docs/依赖管理.md`](docs/依赖管理.md)。

## 3. 干净性

MUST NOT 提交：`*.db`、`*.exe`、`dist/`、`node_modules/`、`*.orig`、`*.rej`、`vite.config.js.timestamp-*.mjs`。这些已列入 `.gitignore`。

## 4. 唯一范例与代码生成

- 新增业务模块 MUST 参考 `backend/_example/`（黄金路径唯一范例），禁止参考 `views/system/` 五件套（它们是历史模块，已互相漂移）。

- 优先使用 `make gen name=<模块名> [group=<分组 path>]` 从范例生成骨架，再填充 `// TODO: 业务逻辑` 锚点。

  - 不传 `group`：自建分组（分组 path=<复数>，首叶子 `path: ''`，URL 为 `/<复数>`）

  - 传 `group=<已存在分组 path>`：把新模块注入该分组的 `children`（URL 为 `/<group>/<复数>`）

- 详细导航见 [`docs/map.md`](docs/map.md)。

> 与 README 的分工：README 讲「基座有哪些能力」，本文件讲「新增代码照着谁写」。
> 「系统管理五件套」是可运行的能力实现（开箱即用），但不是代码范例——范例唯一指向 `backend/_example/`。

## 4.1 前端菜单 MUST 归入分组（menu-grouping）

- `frontend/src/router/index.js` 的 `path: '/'` 路由 `children` MUST 采用两级结构：外层是分组容器（`path` + `meta.title` + `meta.icon`，无 `component`/`name`），内层是叶子页面。

- 现有「系统管理」五件套（用户/角色/权限/字典/日志）已收进 `path: 'system'` 分组；新增业务模块 MUST 归入分组（用 `make gen group=` 或按 `menu-grouping` 结构手工写 router），**禁止裸挂顶层**。

- 分组可达性：分组必须满足「首叶子 `path: ''` 或 分组自身声明 `redirect`」之一，否则直接访问分组 URL 会 404。

- 该约束由 ESLint 自定义规则 `eslint-rules/menu-group.js` 强制（`make lint` 报红），AST 解析不到根路由时也 MUST 报错而非静默放行。

- 详见 `openspec/changes/menu-grouping/`。

## 5. 验证入口

- 改完代码 MUST 跑 `make test`（含架构护栏 guard 测试）与 `make smoke`（冒烟），不得只 `go build`。

- guard 测试把分层铁律/响应协议/模型完整性编译成了会红的静态检查，违反即构建失败。

## 6. 关联字段禁止手填 ID（lookup）

- 增删查改（CRUD）表单里的**关联字段** MUST NOT 让人手填 ID：`*_id` / `*_ids` / `*Id` / `*Ids` 一律用选择控件（下拉、树选择、穿梭框），用户只看名称，ID 由控件回填；placeholder / label 也不得写「请输入部门ID」这类文案。

- PC 端唯一范例是 `frontend/src/components/LookupSelect.vue`（`:options` 取本地数据、`:load` 异步取数、`tree` 出树选择），禁止每个页面各写一份 options 归一与回显逻辑；移动端/小程序端用各自 picker，数据源同样来自列表接口或字典。

- 该约束由 ESLint 自定义规则 `eslint-rules/no-id-input.js` 强制（`make lint` 报红，三端 `.vue` 全生效）。表格列展示 `prop="dept_id"`、`el-select`/`el-tree-select` 绑定同名变量均允许——规则只拦输入框。

## 7. 演示模式（demo-mode）

基座对外演示时是「只给看不给改」：数据不能被改乱，演示账号不能被改掉密码。这条规则 MUST 自动覆盖**以后新加的业务模块**，所以限制做在中间件里，而不是每个控制器里各判一次。

- 开关：`config.yaml` 的 `demo.enabled`，可用环境变量 `BASE_BACKEND_DEMO=true` 覆盖；默认 `false`，关闭时行为 MUST 与未引入该能力时完全一致。

- 拦截矩阵（由 `middleware.DemoGuard` 实现，所有规则集中在 `backend/middleware/demo.go` 顶部的三张表里，禁止写 if 链）：

  | 资源段 | GET | POST | PUT / PATCH | DELETE |
  | --- | --- | --- | --- | --- |
  | `users` / `roles` / `permissions` / `departments` / `logs` | 放行 | 拦截 | 拦截 | 拦截 |
  | `dict` | 放行 | 放行 | 拦截 | 拦截 |
  | 其他（业务模块） | 放行 | 放行 | 放行 | 拦截 |
  | `auth/password` | — | — | 拦截 | — |
  | `auth/logout` | — | 放行 | — | — |

- 新增路由 MUST 注册在 `router.go` 的 `protected` 组下（`DemoGuard` 挂在该组，一处覆盖全部）。直接注册到 `api` 公开组且含写方法的，视为违反本条。

- 语义上是删除、但 HTTP 方法是 `POST` 的破坏性接口（如退款、清空、重置、批量撤销），MUST 在 `demo.go` 的规则表里显式登记，不得依赖「POST 放行」的默认策略。

- 拦截 MUST 走 `utils.Locked`（HTTP 423 + 中文原因）。MUST NOT 用 `utils.Forbidden`（403）：三端共享请求工厂会把 403 归一成「没有权限执行此操作」，用户会误以为账号有问题。

- 前端 MUST NOT 隐藏写操作按钮或自建「演示模式」判断来绕过。口径是**保留按钮、点击提示**，服务端是唯一防线；`/api/system/info` 的 `demo_mode` 只用于标识与埋点。

- 改动演示逻辑 MUST 跑 `make test`（`middleware/demo_test.go` 覆盖矩阵）与 `make smoke-demo`（真实进程验证中间件确实挂上）；只跑单测不足以证明挂载生效。


## 8. 主题色（theme-consistency）

全站主色只有 `frontend/src/utils/colorExtract.js` 一个真相（`DEFAULT_PRIMARY`）；两端文件 MUST 逐字节一致，由 `internal/guard/color_extract_test.go` 强制。

- `deriveThemeVars` MUST 同时派生两套变量：Element Plus 的 `--el-color-primary*` / `--brand-*`，以及 Vant 的 `--van-blue` / `--van-primary-color`。只派生前者会让移动端按钮、标签、开关、tabbar 停在 `#1989fa`。
- 业务组件的 `.vue` / `.css` MUST NOT 裸写主色 hex（`#1989fa`、`#409eff`、`#3f6ef5`、`#1f6feb`、`#0d3b8c`、`#ecf5ff`），只能写 `var(--变量, fallback)`；由 `scripts/smoke-theme-consistency.mjs`（`make smoke-theme`）拦截。
- 品牌信息（名称/logo/favicon/主题色）拉取入口：PC 在 `layout/Layout.vue`、移动端在 `App.vue`。MUST NOT 在页面级重复请求——不经过该容器的页面（如移动端列表/新增页）刷新后主题变量为空，按钮会退回组件默认色。
- 无 logo、提取失败、提取异常三种情况 MUST 调 `applyDefaultTheme()` 注入统一默认主题，MUST NOT 用 `clearThemeVars()` 清空后交给各端 CSS fallback（那正是三处蓝并存的来源）。
- 侧边栏这类深色导航区域 MUST 用 `--brand-to`（fallback `#0d3b8c`）作底色，MUST NOT 写固定 `#001529`；选中项竖条用 `--el-color-primary`，hover 用半透明白（EP 默认 hover 底色为浅蓝，在深色底上会闪白）。
- `BRAND_CACHE_VERSION` 在变量族结构变化时 MUST +1，否则老用户命中旧缓存只会注入旧变量，表现为「升级了但没变」。

改动主题相关代码 MUST 跑 `make smoke-theme` 与 `make test`。

