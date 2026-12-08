## Why

每个列表页都重写一遍「查询条件 + 分页 + loading + 重置 + 空态」。lfd-crm 实测 11 个业务页共 4992 行，其中 `search-card` 12 处、`handlePageChange` 10 处、`el-pagination` 14 处——同一套分页逻辑复制了十几次，逐页修 bug 时必然漏改。

基座自带的 6 个系统页也各自手写了 `fetchList / handleSearch / handleReset / handlePageChange / handleSizeChange`，语义已经开始分叉（有的重置不回首屏，有的把分页塞进 query 一起发请求）。

来源：`docs/基座可抽取能力-功能描述.md` P0-2。

## What Changes

- 新增 `frontend/src/composables/usePagedList.js`：一个组合式函数收敛列表页的取数、分页、loading、查询/重置/翻页行为，含空值省略与并发竞态保护。
- 新增 `frontend/src/components/SearchCard.vue`：只负责「条件区 + 查询/重置按钮」的排版，不接管表格。
- 把系统用户页与操作日志页改为使用该组合式，作为基座内的接入范例；页面视觉与交互不变。
- 新增 `scripts/smoke-paged-list.mjs`：在 Node 里直接跑组合式函数，断言「查询回首屏、重置还原原型、空值省略、竞态只认最后一次、异常后 loading 复位」。

## Capabilities

### New Capabilities
- `paged-list`: 列表页查询与分页的统一组合式契约，含空值省略、竞态保护、重置语义与可选的查询条件容器。

### Modified Capabilities
- （无）被改造的两个页面行为不变，不改变任何既有规格要求。

## Impact

- 前端：`src/composables/usePagedList.js`（新增）、`src/components/SearchCard.vue`（新增）、`views/system/user/index.vue`、`views/system/log/index.vue`。
- 脚本：`scripts/smoke-paged-list.mjs`（新增）、`Makefile`（新增 `smoke-list` 目标）。
- 依赖：零新增（只用 Vue 自带的 `ref` / `reactive`）。
- 接口：请求参数名沿用基座后端的 `page` / `page_size`（可配置），不改任何 API。
