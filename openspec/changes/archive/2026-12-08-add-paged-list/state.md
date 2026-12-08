# 变更状态

mode: standard
档位: M
形态: 网页（PC 基座前端）
技术栈: Vue 3.4 + Element Plus 2.6 + Vite 5；校验用 Node 22 直接 import 组合式函数
验收方式: make test / make lint / node scripts/smoke-paged-list.mjs / cd frontend && npm run build / 浏览器手测（待人工确认）
更新: 2026-12-08

## 口径

已定口径（来源：`docs/基座可抽取能力-功能描述.md` P0-2）：
1. 返回契约按文档：`{ list, total, loading, query, page, pageSize, fetch, search, reset, handlePageChange }`，另加 `handleSizeChange`。
2. 空值 `''` / `null` / `0` 默认不参与请求，`omitEmpty: false` 关闭。
3. `search` 回第 1 页；`reset` 还原原型并重查；`handlePageChange` 只翻页。
4. 不做 `<CrudTable>` 一体化组件。

推断口径（待确认）：
1. 分页参数名默认 `page` / `page_size`（对齐基座后端 `utils.GetPageParams`），可用 `pageKey` / `pageSizeKey` 覆盖 → 若否决需改后端或改默认值。
2. 本次只改造用户页与日志页作为范例，其余 4 个系统页保持原样 → 若要一次改完，需追加 4 页回归任务。

## 闸门

- 用户原话：「按照 docs/基座可抽取能力-功能描述.md 来开发」，文档固定契约与验收，视为蓝图预授权；摘要已向用户展示。
- 在途变更 `fix-mobile-deploy-runtime`、`dict-management-split` 不做任何改动（本变更不碰 dict 页）。

## 进度

实现批次：第 1 批 = 组 1+2（主文件 `usePagedList.js`），第 2 批 = 组 3+4（校验与验收）。

## 验收（2026-12-08）

结论：**通过**

- 构建：`frontend npm run build` 通过
- 逻辑：`make smoke-list`（9 个行为用例：竞态、异常复位、空值省略、immediate 无未捕获异常）+ 页面行数不增加断言
- 交互：浏览器实测——用户页 13 条/10 行、关键字 tester1 → 4 条、重置 → 13 条、第 2 页 3 行、切 20 条/页 → 13 行；日志页 14 条、users → 12 条、zzz-no-match → 0 条（空态「暂无数据」）、翻第 2 页 4 行
- 视觉：无异常样式（截图见 /tmp/wb-shots/login-log-search.png）

证据日志：`/tmp/workbuddy-admin-scaffold-list-query-verify.log`

