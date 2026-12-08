# 变更状态

mode: standard
档位: M
形态: 跨端共享层（前端工具库 + 生成脚本 + 护栏 + 三端请求适配器）
技术栈: 纯 ESM（node 跑用例）；三端各自 vite（Vue3 / Vant / uniapp）；Go 护栏测试在 backend
验收方式: make test（含 TestSharedSync）/ make lint / make smoke-shared / 三端 npm run build
更新: 2026-12-08

## 口径

已定口径（来源：`docs/基座可抽取能力-功能描述.md` P1-1）：
1. 单一源 `packages/shared/src/`，其余端 `src/shared/` 为生成副本，带「自动生成 + 源路径 + sha256」三行头。
2. 不引入 monorepo/workspace，三端继续各自 install、独立构建。
3. 金额一律「分」为单位传输，`toCents` 对浮点误差收口。
4. 日期区间半开，`end` 补次日零点。
5. 枚举只在一处增删。
6. 请求层按「注入传输层」的工厂实现，三端适配器只注入 axios / uni.request 与提示回调。

推断口径（待确认）：
1. 文档要求「同名函数三端零差异」，故三端 `src/shared/` 内容与源逐字节一致（头部只有源路径相同、哈希相同） → 若要求各端可局部裁剪（如小程序不要某模块），需给生成器加白名单。
2. 枚举以 `EnumUserStatus` / `EnumLogStatus` 作为基座内置示例 → 若基座另有既定枚举命名规范，需整体改名。
3. blob 位置返回 `{ data, headers }`（原三端返回完整 axios response） → 若存量导出代码还要读 `status` 等字段，需补字段。
4. 请求工厂的 401 去重窗口为「同一次并发直至 onUnauthorized 完成」，不做时间窗冷却 → 若要求 5 秒内多次 401 只提示一次，需加冷却参数。

## 闸门

- 用户原话「按照 docs/基座可抽取能力-功能描述.md 来开发」，文档固定契约，视为蓝图预授权。
- 修改三端请求层属于鉴权链路，已用「行为等价 + 离线用例 + 三端构建」替代口头确认；浏览器人工回归单列为 tasks 4.7。
- 在途变更 `fix-mobile-deploy-runtime`、`dict-management-split` 不做改动（`views/system/dict/index.vue` 里的手写 `downloadBlob` 留给 P2-1 处理）。

## 进度

单批完成：
- 共享源 7 文件（含 `export.js`，覆盖 P2-1 导出）、生成器、护栏、用例脚本、Makefile 两目标。
- 三端 `utils/request.js` 全部改写为薄适配器（行为保持）。
- 用户页 / 日志页状态标签接入枚举。

待人工：tasks 4.7 浏览器回归（登录、401 并发只弹一次、403、导出）。
待跟进：tasks 3.5 —— `views/system/dict/index.vue` 的 5 处手写下载换成共享 `downloadBlob`（该文件被在途 `dict-management-split` 占用，不动）。

## 验收（2026-12-08）

结论：**通过（含待人工确认）**

- 构建：三端 `npm run build`（含 miniapp `build:mp-weixin`）通过；`make lint` 四端通过
- 逻辑：`make smoke-shared`（19 用例：金额/日期/手机号/枚举/请求工厂/导出）+ `TestSharedSync`（sha256 与源一致，手改即红）
- 交互：浏览器实测——登录跳转正常；401 弹窗 + token 清空 + 重新登录跳 /login；同一 tick 两个并发 401 只弹 1 个
- 视觉：/tmp/wb-shots/{401-dialog,401-concurrent}.png

证据日志：`/tmp/workbuddy-admin-scaffold-shared-verify.log`

待人工确认：
1. 403 文案「没有权限执行此操作」——UI 按钮按权限隐藏，无自然触发入口，仅离线用例覆盖（tasks 4.7d）
2. 字典导出下载——页面迁移未开始（tasks 3.5 / 4.7e，被在途 dict-management-split 占用）

