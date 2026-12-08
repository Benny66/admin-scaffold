## Context

基座前端 6 个系统页各自手写列表逻辑，分页参数塞在 `query` 里与业务条件混在一起（`query.page` / `query.page_size`），`handleSizeChange` 有的会回首屏、有的不会。后端 `utils.GetPageParams(c.Query("page"), c.Query("page_size"))` 与 `utils.SuccessPage` 固定了 `page` / `page_size` / `list` / `total` 的对外形状。

本变更要把「条件 + 分页 + loading + 重置」收敛为一个组合式函数，同时不改后端契约、不引入组件级 CRUD 框架。

## Goals / Non-Goals

**Goals:**
- 单页只需声明 fetcher 与 query 原型，其余行为由组合式提供。
- 空值省略、竞态保护、异常复位这三条易错行为有确定的实现与自动化断言。
- 可以在 Node 里直接跑通（不依赖 DOM），使 `make smoke-list` 成为真正可执行的证据。

**Non-Goals:**
- 不做 `<CrudTable>` 一体化组件：列定义、合并单元格、行内操作差异过大，强行统一会限制业务（文档「不做什么」）。
- 不接管二次确认、表单弹窗、导出等页面特有逻辑。
- 不改后端分页参数或响应结构。
- 不做多端（mobile/miniapp）适配，本次只落 PC 端。

## Decisions

### D1：page / pageSize 用 ref 独立存在，不再塞进 query

现状把 `page` / `page_size` 放进 `query`，导致「重置」时必须记得把它们也还原，且 `Object.assign(query, form)` 这类写法会把页码带错。拆出来后：`query` 只装业务条件，`reset()` 只需还原业务条件原型；分页由 `page` / `pageSize` 单独管理，语义边界清晰。

### D2：请求参数在发送时拼装（buildParams），不在 query 上挂分页键

`buildParams()` 每次发送时浅拷贝 `query` 并追加分页键，`query` 本身永远干净。这样 `reset()` = 还原原型，不需要「删掉 page 键」这类补丁；也让 `omitEmpty` 只作用于业务条件，不会误删分页参数。

### D3：竞态用递增序号，只比对「是否最后一次」

每次 `fetch` 自增 `seq` 并记住本次序号，响应回来时若 `seq` 已变化即丢弃（含 loading 的置位判断）。不用 AbortController：请求本身不必取消（拦截器要负责错误提示），只需保证状态不被旧响应覆盖。

### D4：异常向上抛，但自动首屏加载吞掉 rejection

`fetch()` 返回的 Promise 会 reject（保持「不吞异常」），调用方可用 try/catch 或拦截器提示；`immediate: true` 时的首次加载是引擎自己发起的，调用方没有 catch 机会，故内部 `.catch(() => {})`，否则每个页面控制台都会出现未捕获异常。`loading` 的复位写在 `finally` 且仍受 `seq` 守卫，保证迟到响应不会把新请求的 loading 关掉。

### D5：`handleSizeChange` 作为附加返回项

文档契约只列了 `handlePageChange`，但基座分页器带 `sizes` 选择器，必须有人处理 `@size-change`。把它作为 `handleSizeChange` 一并返回，避免每个页面再手写一遍「改条数 + 回第一页」。

### D6：SearchCard 只管排版，属性透传到根元素

`<SearchCard>` 内部是一个 `el-card` + 内联 `el-form`，条件项走默认插槽、按钮区固定。业务传的 `data-tour` 会因 Vue 属性继承落到根 `div.el-card` 上，引导引擎无需感知组件边界。表格与分页不进组件，避免变成又一个「什么都管」的 CRUD 壳。

## Risks / Trade-offs

- **R1 逐页替换需要回归**：本次只改用户页与日志页作为范例，其余 4 页保持原样；行为等价由 `scripts/smoke-paged-list.mjs` 与手测覆盖，未替换的页面不受影响。
- **R2 `0` 默认被省略**：`status: 0` 这类合法枚举值会被漏发。这是文档明确的口径（`omitEmpty: false` 可关闭），但业务接入时必须知道这条；已在组合式文件头写明。
- **R3 组合式函数在 Node 中执行依赖 Vue 的 `ref` / `reactive`**：这两个 API 不依赖 DOM，`vue` 的 ESM 构建在 Node 22 下可直接 import；若未来 Vue 升级改变导出条件，脚本会先报错而不是静默跳过。
