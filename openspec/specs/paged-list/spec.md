# paged-list Specification

## Purpose

TBD - created by archiving change add-paged-list. Update Purpose after archive.

## Requirements

### Requirement: 组合式函数的返回契约

`usePagedList(options)` MUST 返回 `{ list, total, loading, query, page, pageSize, fetch, search, reset, handlePageChange, handleSizeChange }`，其中 `list` / `total` / `loading` / `page` / `pageSize` 为响应式引用，`query` 为响应式对象且其初始键值 MUST 来自 `options.query` 原型。`options.fetcher` MUST 必填，缺失时 MUST 立即抛错而不是等到首次请求。

#### Scenario: 页面按契约解构使用
- **WHEN** 页面写 `const { list, total, loading, query, page, pageSize, search, reset, handlePageChange } = usePagedList({ fetcher, query: { keyword: '' } })`
- **THEN** 模板可直接用这些值渲染表格与分页器，无需页面自己维护 loading 与总数

#### Scenario: 漏传 fetcher
- **WHEN** 调用 `usePagedList({})`
- **THEN** 立即抛出明确的错误信息，不发起任何请求

### Requirement: 查询、重置与翻页语义

`search()` MUST 先把页码回到 1 再请求；`reset()` MUST 把 `query` 还原成原型（新增过的键 MUST 被移除）并把页码回到 1 后请求；`handlePageChange(p)` MUST 只改页码并请求，不得清空查询条件；`handleSizeChange(s)` MUST 改每页条数、把页码回到 1 后请求。

#### Scenario: 第 3 页改条件再查询
- **WHEN** 用户在第 3 页输入关键字并点「查询」
- **THEN** 请求页码为 1，而不是继续停在第 3 页

#### Scenario: 重置
- **WHEN** 用户在任意页点「重置」
- **THEN** 条件恢复成初始原型、页码回到 1、重新请求

#### Scenario: 只翻页
- **WHEN** 用户点第 2 页
- **THEN** 当前查询条件原样带过去，页码为 2

### Requirement: 空值不参与请求

`''`、`null`、`undefined`、`0` MUST 默认不出现在请求参数里；`omitEmpty: false` 时 MUST 原样传入（包括 0 与空串）。

#### Scenario: 未填关键字
- **WHEN** `query.keyword` 为 `''` 且未关闭空值省略
- **THEN** 请求参数里不含 `keyword` 键

#### Scenario: 需要显式传 0
- **WHEN** 调用时传 `omitEmpty: false`，且 `query.status` 为 `0`
- **THEN** 请求参数里带 `status: 0`

### Requirement: 分页参数名可配置

请求参数 MUST 默认使用 `page` 与 `page_size`（与基座后端一致），并 MUST 允许通过 `pageKey` / `pageSizeKey` 覆盖，以适配参数名不同的后端。

#### Scenario: 后端用 pageNum
- **WHEN** 调用时传 `pageKey: 'pageNum', pageSizeKey: 'pageSize'`
- **THEN** 请求参数里出现 `pageNum` 与 `pageSize`，不再出现 `page` / `page_size`

### Requirement: 异常不吞、loading 必复位

`fetcher` 抛错时 `fetch()` MUST 把错误继续向上抛（由统一拦截器负责提示），且 MUST 保证 `loading` 复位为 `false`。列表与总数 MUST 保持上一次成功的结果，不得被清空。

#### Scenario: 请求失败
- **WHEN** `fetcher` 返回 rejected Promise
- **THEN** 调用方拿到该异常，`loading` 为 `false`，`list` 仍是上一次的数据

#### Scenario: 首屏自动加载失败
- **WHEN** `immediate: true` 且首次请求失败
- **THEN** 页面不出现未捕获的 Promise 异常（内部对自动加载吞掉 rejection，仅保留 loading 复位与全局提示）

### Requirement: 并发竞态保护

同一实例内并发请求 MUST 只采纳最后一次发出的响应；先发出但后返回的响应 MUST 被丢弃，不得覆盖 `list` / `total`，也不得把 `loading` 提前置为 `false`。

#### Scenario: 快速连点翻页
- **WHEN** 用户连续点第 2 页与第 3 页，第 3 页的响应先返回、第 2 页的响应后返回
- **THEN** 表格展示第 3 页的数据，第 2 页的迟到响应被丢弃

### Requirement: 查询条件容器组件

基座 MUST 提供可选组件 `<SearchCard>`，只负责「条件区 + 查询/重置按钮」的排版并抛出 `search` / `reset` 事件，MUST NOT 接管表格、分页或取数逻辑。`<SearchCard>` 透传的 `data-tour` 等属性 MUST 落在其根元素上（供引导锚点使用）。

#### Scenario: 页面接入 SearchCard
- **WHEN** 页面用 `<SearchCard @search="search" @reset="reset">` 包住条件项
- **THEN** 条件区与按钮排版由组件负责，点击「查询」「重置」分别触发对应组合式函数，表格仍在页面内自行渲染

#### Scenario: 引导锚点挂在 SearchCard 上
- **WHEN** 页面写 `<SearchCard data-tour="user-search">`
- **THEN** 该属性出现在组件根元素上，引导引擎能按 `data-tour` 命中

### Requirement: 接入后的行为等价与代码收敛

改造后的列表页 MUST 保持与原实现一致的查询、翻页、重置行为与视觉呈现。页面脚本中的列表样板代码（`fetchList`、`handleSearch` / `handleReset` / `handlePageChange` / `handleSizeChange` 的自写实现、`loading` 与 `total` 的手工维护）MUST 归零，页面脚本总行数 MUST 不增加；`scripts/smoke-paged-list.mjs` MUST 打印每个已改造页面的「改造前 / 改造后」脚本行数并断言不增加。

#### Scenario: 用户管理页改造
- **WHEN** 打开用户管理页
- **THEN** 默认加载第 1 页、查询/重置/翻页/每页条数行为与改造前一致，且页面脚本不再出现 `fetchList` 与分页处理函数的自写实现

#### Scenario: 统计口径可复核
- **WHEN** 运行 `node scripts/smoke-paged-list.mjs`
- **THEN** 输出每个已改造页面的脚本行数对比，且当前行数不大于基线
