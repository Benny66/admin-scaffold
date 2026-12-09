# mobile-workbench Specification

## Purpose

TBD - created by archiving change mobile-workbench. Update Purpose after archive.

## Requirements

### Requirement: 登录落地页 MUST 是工作台三段式

移动端 `/`（登录后首屏）SHALL 依次呈现三段：① 品牌/欢迎条（logo 或首字母头像 + 时段问候语 + 系统名）、② 今日统计（指标卡）、③ 快捷操作（宫格）。段序不可调换，业务差异 MUST 通过配置登记而不改动结构。

#### Scenario: 登录后进入工作台
- **WHEN** 用户用有效账号登录移动端
- **THEN** 首屏显示欢迎条、今日统计卡与快捷操作宫格三段，底部显示一级导航

#### Scenario: 统计接口不可用
- **WHEN** `GET /api/dashboard/summary` 超时或报错
- **THEN** 统计卡显示「—」并给出可点重试的提示，快捷操作宫格与底部导航保持可用

### Requirement: 工作台统计 SHALL 由后端统一口径

系统 SHALL 提供 `GET /api/dashboard/summary`，返回 `{ date, stats: [{ key, title, value, unit }] }`，其中「今日」MUST 按服务器时区自然日以半开区间 `[start, end)` 计算；`value` 取不到时 MUST 返回 `null` 而非 0。

#### Scenario: 查询今日汇总
- **WHEN** 已登录用户请求 `GET /api/dashboard/summary`
- **THEN** 返回当天日期与四项统计（今日新增用户、用户总数、今日登录、今日操作），每项带稳定 `key`

#### Scenario: 未登录访问汇总
- **WHEN** 未携带 token 请求该接口
- **THEN** 返回 HTTP 401，业务码沿用统一响应封装，不下发任何统计数字

### Requirement: 工作台内容 MUST 由唯一配置文件登记

`mobile/src/config/workbench.js` SHALL 是统计项（`workbenchStats`）与快捷操作（`quickActions`）的唯一登记点。每条快捷操作 MUST 声明 `to`（真实路由）与可选 `permission`（后端权限码）；`primary: true` 全站至多一条。

#### Scenario: 新增业务后出现在工作台
- **WHEN** 开发者在 `config/workbench.js` 增加一条 `quickActions` 并注册对应路由
- **THEN** 该入口出现在工作台宫格，点击进入对应页面

#### Scenario: 配置指向不存在的路由
- **WHEN** `quickActions[].to` 在 `router/index.js` 中不存在，或对应页面文件缺失
- **THEN** `make smoke-mobile` 失败并列出该 `to`，不得进入提交

#### Scenario: 权限码与后端不一致
- **WHEN** 配置中的 `permission` 未出现在 `backend/database/database.go` 的权限种子里
- **THEN** 护栏失败并列出该权限码

### Requirement: 底部导航 MUST 只出现在一级页面

底部导航 SHALL 由 `App.vue` 依据路由 `meta.tabbar` 统一挂载，tab 数量 MUST 控制在 2–3 个一级页；带 `permission` 的流程页（新增、编辑、详情、列表）MUST NOT 声明 `tabbar: true`。

#### Scenario: 进入新增页
- **WHEN** 用户从工作台点击「新增用户」进入 `/system/user/create`
- **THEN** 底部导航隐藏，页面顶部返回箭头可用

#### Scenario: 在流程页误标 tabbar
- **WHEN** 某条带 `permission` 的路由声明了 `tabbar: true`
- **THEN** 护栏失败并列出该路由

### Requirement: 快捷操作目标页 SHALL 遵守关联字段与列表范式

工作台快捷操作指向的页面 MUST 遵守既有 `lookup-fields` 约束（关联字段用选择器，禁止手填 ID）与移动端列表范式（`van-list` 触底加载 + 下拉刷新，用后端 `total` 判断到底）。

#### Scenario: 新增用户选择部门与角色
- **WHEN** 用户在新增页点击「所属部门」或「角色」
- **THEN** 分别弹出部门选择器（显示部门名称）与角色多选，字段回填名称而非主键，提交体仍为主键

#### Scenario: 列表加载与搜索
- **WHEN** 用户进入用户列表并输入关键字搜索
- **THEN** 列表按关键字重新请求第一页，触底继续加载，取满 `total` 后显示「没有更多了」

### Requirement: 工作台契约 MUST 可一条命令复验

项目 SHALL 提供 `scripts/smoke-mobile-workbench.mjs` 并被 `make smoke-mobile` 调用，静态校验三段式组件、tabbar 归属、`to` 与页面文件、权限码种子一致性、`primary` 唯一性。

#### Scenario: 运行护栏
- **WHEN** 执行 `make smoke-mobile`
- **THEN** 先跑函数式样式契约，再跑工作台契约，全部通过时退出码为 0 并逐条打印通过项
