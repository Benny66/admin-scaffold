## Context

基座前端是 Vue 3.4 + Vue Router 4 + Pinia + Element Plus 2.6 + Vite 5，没有 composables 目录，没有第三方引导库。权限判定已收敛到 `stores/app.js` 的 `hasPermission(code)`，`v-permission` 指令复用它；后端 `router/router.go` 的 `PermissionRequired("...")` 是权限码的事实来源，`database/database.go` 的 `【gen:permissions】` 块是权限表登记处。

引入这份能力的动因是业务项目 lfd-crm 里 895 行 PC-only 引导代码无法复用、移动端与小程序完全没有。基座要做的是把它做成「配置驱动 + 三个接入点」，而不是照搬那 895 行。

## Goals / Non-Goals

**Goals:**
- 业务新增一条引导流程只需改 `flows.js` 与页面加 `data-tour`，不动引擎。
- 引擎零第三方依赖，纯 Vue 3 组合式实现，能被 H5 端在后续复用。
- 权限、已看过状态、锚点缺失三类边界全部有确定行为，不出现「卡在空白遮罩」。
- 校验可脚本化：一条 `make smoke-guide` 证明内容表与页面、权限表一致。

**Non-Goals:**
- 不做多语言文案（文案就是 `flows.js` 里的中文字符串）。
- 不做服务端下发引导内容。
- 不做引导完成率埋点。
- 不做录屏式/视频式引导。
- 本期不落地移动端与小程序：引擎写成与 DOM 解耦的结构，但 `data-tour` 在小程序端的等价方案不在本变更内。

## Decisions

### D1：遮罩用「hole 元素 + box-shadow 扩散」而非四块 div 拼接

目标位置的定位元素自身带 `box-shadow: 0 0 0 9999px rgba(0,0,0,.55)` 形成挖洞，配合 `border-radius` 与描边形成聚光灯。四块 div 拼接需要对每个方向分别算尺寸，圆角与翻转时极易出缝。代价是 hole 元素必须高于捕获点击的遮罩层，故 hole 设 `pointer-events: none`，点击穿透到遮罩 → 按需求变成「下一步」。

### D2：状态放模块级 reactive 单例，不放 Pinia

引导是「全局单实例 UI」而不是业务状态：`<GuideTour />` 与 `<PageGuideButton />` 都要读同一份当前步骤，但没有任何页面需要注入它。放 `guide/store.js` 的模块级 `reactive` 可以避免为 UI 瞬时状态引入一个 store，也避免 store 目录被无关状态污染。

### D3：等目标出现用 rAF 轮询 + 超时，不用 MutationObserver 全场监听

步骤切换时最多等待 3s：每帧 `document.querySelector` 一次。MutationObserver 监听整个 document 子树在路由切换与表格渲染时回调极频繁，为了一个「等一个元素出现」的短时任务不值当。超时即跳过该步（需求「锚点缺失的健壮性」），跳过时不做任何视觉过渡，直接进入下一步。

### D4：定位翻转在「测量阶段」完成，气泡用 fixed + transform

气泡先以 `visibility: hidden` 渲染拿到自身尺寸，再按 `placement` 与视口剩余空间决定是否翻转到对侧，最后以 `left/top` + `translate(-50%, ...)` 落位。用 fixed 定位而非 absolute 是为了避开页面上任意祖先的 `overflow/transform` 造成的定位基准漂移。

### D5：已看过状态用「一个 key 存数组」而不是每个流程一个 key

`guide_seen_<userId>_v<GUIDE_VERSION>` → `["system-user", ...]`。单 key 让版本升级只需换 key 名即整体失效（D6），也避免 localStorage 里堆积大量一次性 key。写入用 try/catch 包裹，失败时把本次会话的「已看过」记在模块内 `Set`，行为退化为内存标记。

### D6：`GUIDE_VERSION` 编进 key，不做迁移

版本变化 = 全部重新引导（需求如此）。不做「老版本记录迁移到新版本」，因为迁移的目标是「不要重新弹」——与升版本的意图相反。

### D7：校验拆成 JS 脚本 + Go 静态护栏，两者不重复

`smoke-guide.mjs` 负责需要读页面文件的检查（route → 页面文件、target 是否真的在页面里），因为前端文件解析天然属于前端工具链；`guide_flow_test.go` 只做不需要渲染的静态断言（流程 key 唯一、权限码 ⊆ `router.go`、脚本存在），这样 `make test` 就能在 CI 拦住「权限码写错」这类最贵的错误，而不用在 Go 测试里跑 Node。

route → 页面文件的映射规则写死在脚本里并注释：`/system/user` → `frontend/src/views/system/user/index.vue`（菜单分组约定），非约定的路由在脚本的 `ROUTE_FILE_OVERRIDES` 里显式登记，映射不到即失败——不做启发式猜测。

### D8：`auto` 由 `<GuideTour />` 在「已登录 + 路由就绪」后判定

`App.vue` 全局挂载，`GuideTour` 内部 `watch` 用户与路由：未登录不启动；登录后取第一条 `auto && 有权限 && 未看过` 的流程启动。这样业务不需要在登录成功回调里手动触发。

## Risks / Trade-offs

- **R1 移动端手指与气泡在极窄屏可能压住目标**：已用视口收敛（气泡宽度 `min(320px, 100vw - 32px)`）与翻转规避，但真正的小程序端适配不在本期，验收只覆盖 PC + 浏览器窄屏模拟。
- **R2 表格内锚点随翻页/筛选消失**：等待超时会跳过该步；若目标在后续步骤才出现，用户看到的是「少一步」而不是报错，这是有意的取舍（不阻塞主流程）。
- **R3 `box-shadow` 9999px 在极端浏览器可能裁剪**：现代内核均不裁剪固定定位元素的阴影；若出现，退路是改用 `clip-path` 挖洞，成本可控。
- **R4 校验脚本的 route 映射依赖目录约定**：约定外的路由必须手工登记 overrides，否则脚本报红。这是显式的（报错而非静默放过），但会给维护者增加一条登记动作。
