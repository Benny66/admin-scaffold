## Context

三端结构：`frontend/`（Vue3 + Element Plus + axios）、`mobile/`（Vue3 + Vant + axios）、`miniapp/`（uniapp + uni.request，无 axios）。三份 `utils/request.js` 逻辑同构但各写一遍；金额/日期/手机号在基座里没有公共实现。

构建形态是「三个独立应用，各自 install、各自 vite」，根目录只有 Makefile 与共享脚本。ESLint flat config 用 `no-restricted-imports` 禁 axios（`**/utils/request.js` 豁免）、`no-restricted-syntax` 禁 `uni.request`（`miniapp/src/utils/request.js` 豁免）。

## Goals / Non-Goals

**Goals:**
- 共享实现只有一份，三端副本由脚本生成且可被 CI 判定「是否同步、是否被手改」。
- 金额、日期区间、手机号、枚举四个高频口径在任何端都不会分叉。
- 请求层的行为（token、业务码、401/403、skipGlobalError、blob）三端完全一致，且能离线用例覆盖。

**Non-Goals:**
- 不引入 monorepo / npm workspace / pnpm workspace（文档「不做什么」）：三端各自 install 更稳，加 workspace 只会让构建更脆。
- 不共享 UI 组件与业务页面。
- 不做 i18n：文案仍是各端中文。
- 不做令牌刷新：仍由在途的 `auth-token-lifecycle` 负责，本变更只保证行为等价。

## Decisions

### D1：复制生成 + sha256 头，而不是 workspace 软链

workspace 需要三端 `package.json` 认可根依赖，且小程序端对符号链接支持不稳。复制生成把「共享」降级成构建前的确定性操作，代价是生成文件进版本库——用三行头里的 sha256 把「手改」变成会红的测试，代价可控。

### D2：生成头把「源路径 + 哈希」写进文件，而不是只写一句「不要手改」

只有一句提示时，手改照样发生且无法检测。写 sha256 后护栏可以做到两种诊断：哈希与源不符 → 源改未同步；正文哈希与头部哈希不符 → 生成文件被手改。两者提示不同，排查方向也不同。

### D3：请求工厂用「注入 send」而不是「注入 axios 实例」

小程序没有 axios，若工厂依赖 axios 就只能 PC/H5 复用。把传输层抽象成 `send(config) → {status, data, headers}`（要求不因 4xx reject），三端就都能接：axios 侧用 `validateStatus: () => true` 归一，uni 侧直接 resolve。

### D4：适配器保留在 `**/utils/request.js`

ESLint 的 axios / uni.request 豁免是按这个路径写的。适配器换位置会连带改护栏规则，收益为零。共享工厂放在 `src/shared/request.js`，它不 import 任何传输库，天然满足禁令。

### D5：401 去重放在工厂，不放各端

原三端各自用 `is401DialogShowing` / `is401Showing` / `isLoggingOut` 控制并发弹窗，三份实现互相独立。去重移到工厂后只剩一处，回调只负责「清凭证 + 弹窗 + 跳转」。

### D6：blob 位置拿到 JSON 时按错误处理

老实现对 blob 直接返回 `response`，服务端用 `{code:500}` 报错时会被当成文件下载成坏文件。新实现区分 `Blob` 与 JSON：是 Blob 才返回，否则走业务错误提示——这是有意的行为收紧，已写进 spec 场景。

### D7：枚举用 `defineEnum` 生成 `labelOf/valueOf/has`

手工维护 `{ 1: '启用' }` 映射表容易出现「有 value 没 label」的半成品。`defineEnum` 由一份 pair 数组派生出双向映射与 options，未知值统一返回空串，模板不会渲染 `undefined`。

### D8：导出的 CSV 生成与下载放在同一个共享模块

`toCSV` 是纯函数（node 可直接测），`downloadBlob` 依赖 DOM。两者同文件、模块顶层不碰 `URL` / `document`，只在函数体里检查环境：三端可以共用一份文件，小程序 import 不报错，误调用时才拿到明确错误。

### D9：导出消费方迁移暂缓

基座里唯一手写 `Blob + createObjectURL` 的地方是 `views/system/dict/index.vue`（5 处调用），该文件正处于在途变更 `dict-management-split` 中。为避免两份变更互相踩文件，本次只交付共享实现与用例，页面替换等该变更归档后跟进（tasks 3.5）。

## Risks / Trade-offs

- **R1 请求层属于鉴权链路**：三份适配器改完后，登录、401 过期、403、导出下载都依赖同一份工厂。已用 14 个离线用例覆盖工厂行为，三端构建 + lint 通过；浏览器端的登录/过期弹窗仍需人工回归（tasks 中单列）。
- **R2 生成文件进版本库会显得「冗余」**：有人可能想删掉 `src/shared/` 改成构建期生成，那会让 IDE 与 lint 在未构建时找不到模块，故保持入库。
- **R3 miniapp 的 GET params 依赖 uni 的 query 序列化**：只覆盖标量参数；若将来传数组/嵌套对象需在适配器里显式序列化。
- **R5 导出能力暂无消费方**：实现与用例就位但基座页面未迁移（见 D9），属「能力先行、接入跟进」；迁移时口径已被用例锁定，不需要重新验证。
- **R4 `toCents` 用 `toFixed(6)` 归一**：极端大额（>1e15）时字符串化会走科学计数法，业务金额量级不会触及；若出现，改为整数分算法而非放大。
