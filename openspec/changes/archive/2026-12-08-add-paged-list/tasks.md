## 1. 组合式与容器组件

- [x] 1.1 `frontend/src/composables/usePagedList.js`：返回契约、`buildParams` 空值省略、`search/reset/handlePageChange/handleSizeChange`、序号竞态保护、异常上抛 + loading 复位
- [x] 1.2 `frontend/src/components/SearchCard.vue`：条件区默认插槽 + 查询/重置按钮 + `search`/`reset` 事件 + 属性透传

## 2. 基座页面接入

- [x] 2.1 `frontend/src/views/system/user/index.vue`：改用 usePagedList + SearchCard，保留三个 `data-tour` 锚点，视觉与交互不变
- [x] 2.2 `frontend/src/views/system/log/index.vue`：改用 usePagedList + SearchCard

## 3. 校验

- [x] 3.1 `scripts/smoke-paged-list.mjs`：Node 内直接跑组合式，断言首屏回 1、重置还原原型并移除新增键、空值省略与 `omitEmpty:false`、竞态只认最后一次、异常后 loading 复位且 list 保留
- [x] 3.2 `Makefile` 新增 `smoke-list` 目标

## 4. 验收

- [x] 4.1 `make test` 全绿
- [x] 4.2 `make lint` 通过
- [x] 4.3 `node scripts/smoke-paged-list.mjs` 通过
- [x] 4.4 `cd frontend && npm run build` 通过
- [x] 4.5 浏览器手测：用户页/日志页查询、重置、翻页、改每页条数行为与改造前一致（2026-12-08 实测，证据 /tmp/workbuddy-admin-scaffold-list-query-verify.log）
