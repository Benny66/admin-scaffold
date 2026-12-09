# mobile/CLAUDE.md — 移动端（Vant 4 + Vue 3）域宪法

本文件是移动端基建的**硬性约束**。在 `mobile/` 下生成或修改代码前必须读完本节；与根 [`AGENTS.md`](../AGENTS.md) 冲突时以更严格的一条为准。

技术栈：Vue 3 `<script setup>` + Vite + Pinia + vue-router 4 + Vant 4（按需引入）。请求走 `@/utils/request`，接口统一在 `@/api/index.js` 登记。

***

## 1. 登录后落地页 = 工作台，结构固定三段

入口页 `src/views/Home.vue` 不是"欢迎页"，而是**工作台**。任何业务模块加完之后，登录进来看到的第一屏必须是这三段，顺序不可调换：

| 段 | 内容 | 组件 |
| --- | --- | --- |
| ① | 顶部品牌/欢迎条（logo 或首字母头像 + 时段问候语 + 系统名） | 写在 `Home.vue` |
| ② | **今日统计**（2 列指标卡，取不到数显示「—」） | `components/StatCards.vue` |
| ③ | **快捷操作**（4 列宫格，首格为主操作高亮）。"开单 / 添加 / 新增 XX"都挂这里 | `components/QuickActions.vue` |

第四段仅有 `AppFooter`（底部版权），不要往里加菜单。

底部导航由 `components/AppTabBar.vue` 提供，规则见第 3 节。

**判断标准**：新业务加完，如果工作台上既没有它的统计、也没有它的新增入口，视为未交付。

## 2. 工作台配置驱动：只改 `src/config/workbench.js`

禁止在 `Home.vue` 里硬编码业务项、禁止各业务页自己拼一套指标卡。`src/config/workbench.js` 是**唯一登记点**：

```js
// 统计项：key 必须与后端 GET /dashboard/summary 返回的 stats[].key 完全一致
export const workbenchStats = [
  { key: 'today_orders', title: '今日开单', icon: 'orders-o', unit: '单', permission: 'orders:view' },
]

// 快捷操作：to 必须是 router 里真实存在的路径
export const quickActions = [
  { key: 'create-order', title: '开单', icon: 'add-o', to: '/order/create', permission: 'orders:create', primary: true },
]
```

约束：

- `key` 与后端 stats 的 `key` 一一对齐；后端多返回的前端不展示，前端配置了但后端没返回的显示「—」。
- `to` MUST 在 `src/router/index.js` 里存在（`make smoke-mobile` 会静态校验，配错构建期就报）。
- `permission` 填后端权限码；留空 = 登录即可见。前端只负责**藏入口**，不是权限边界，后端照旧校验。
- `primary: true` 一个工作台最多一个，落在宫格首格。
- 统计项的口径与后端 `backend/services/dashboard_service.go` 保持一致；新增统计要先加后端计数，再登记前端。

## 3. 底部导航：只有 `meta.tabbar` 的一级页显示

- `App.vue` 按 `route.meta.tabbar` 决定是否挂 `AppTabBar`，页面自己不要写 tabbar。
- `tabbar: true` 只给一级页（当前是 `/` 工作台、`/mine` 我的）。
- **新增、编辑、详情、列表这类流程页禁止加 tabbar**：中途误触 tab 会把未提交的表单丢掉。
- tabbar 只放 2–3 个一级页。业务入口不要往 tabbar 里塞，走工作台快捷操作——否则每加一个模块底部就多一格，最终不可用。

## 4. 统计接口口径

- 路径 `GET /api/dashboard/summary`，登录即可访问（不挂权限码，统计项由前端按 `permission` 过滤展示）。
- 返回 `{ date, stats: [{ key, title, value, unit }] }`；`value` 取不到时给 `null`，前端渲染「—」。
- 「今日」= 服务器所在时区的自然日，用 `services.DayRange` 的半开区间 `[start, end)`，禁止用 `DATE(created_at) = today` 这类写法（走不了索引）。
- 统计失败 MUST NOT 阻塞业务入口：组件降级为「—」，页面给一条可点重试的提示。

## 5. 关联字段禁止手填 ID（与根 `AGENTS.md` 第 6 节同源）

- 表单里 `*_id` / `*_ids` 一律用选择控件：单选 `van-picker`（树接口先用 `flatten()` 拍平成「上级 / 下级」文本，`value` 仍传主键）、多选 `van-popup` + `van-checkbox-group`。
- 字段设 `readonly` + `is-link`，点了弹选择器，**不要**让用户看到或输入数字 ID。
- 关联数据源码（部门树、角色列表）取不到时静默为空，不阻断提交——这些字段通常可空。

## 6. 列表页范式

`src/views/system/UserList.vue` 是可复制的范例：

- `van-search` + `van-pull-refresh` + `van-list`（触底加载），`PAGE_SIZE = 20`。
- `page` 从 1 开始；结束条件用**后端返回的 `total`** 判断（本页不满一页 OR 累计条数 ≥ total），不要靠"返回空数组"兜底。
- 请求失败即 `finished = true` 收尾，否则 `van-list` 会无限自动重试。
- 空态用 `van-empty`，别留白屏。

## 7. Vant 函数式组件必须显式引入样式

`VantResolver` 只为模板里出现的 `<van-*>` 注入样式。`showToast` / `showConfirmDialog` / `showDialog` 是 JS 调用，样式不会被注入，必须在使用处所在的入口文件显式引入：

```js
import 'vant/es/toast/style'
import 'vant/es/dialog/style'
```

禁止 `import 'vant/lib/index.css'` 全量兜底。`make smoke-mobile` 会扫描源码里用到的函数式 API 并校验对应 style 是否引入。

## 8. 命名与结构

- 目录统一 `stores/`（不写 `store/`）、`components/`、`views/`、`config/`、`api/`。
- 业务页按模块落到 `views/<模块>/`，文件名用 `List` / `Create` / `Edit` / `Detail` 后缀。
- 别名 `@` → `src`。
- 路由用懒加载 `() => import(...)`，并带 `meta.title`。

***

## 新增一个业务模块的检查清单（移动端）

1. `src/api/index.js` 登记接口。
2. `src/views/<模块>/` 写 `List` / `Create`（关联字段用选择器）。
3. `src/router/index.js` 注册路由，流程页**不加** `meta.tabbar`，按需写 `meta.permission`。
4. `src/config/workbench.js` 登记至少一条 `quickActions`（新增入口）与（可选）`workbenchStats`。
5. 需要新统计口径时，先在 `backend/services/dashboard_service.go` 加计数，再登记前端。
6. `make lint` + `npm run build`（在 `mobile/`）+ `make smoke-mobile` 三条全绿。
