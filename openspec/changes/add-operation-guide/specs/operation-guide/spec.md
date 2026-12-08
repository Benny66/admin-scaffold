## ADDED Requirements

### Requirement: 锚点声明契约

页面中任意元素 MUST 通过 `data-tour="<key>"` 声明自己是可被引导的锚点，`key` 在同一页面内唯一。引导引擎 MUST 只依据该属性定位目标，不得要求业务页面引入任何组件、指令或 ref。

#### Scenario: 页面新增一个可引导元素
- **WHEN** 业务在页面上给某个按钮加上 `data-tour="user-create"`
- **THEN** 引导引擎无需任何代码改动即可把该按钮作为引导目标命中

#### Scenario: 同一页面出现重复 key
- **WHEN** 页面内两个元素使用了相同的 `data-tour` 值
- **THEN** 引擎取 DOM 顺序中的第一个，且校验脚本报出重复 key 定位到文件

### Requirement: 引导内容表单点维护

业务 MUST 只维护一份内容表 `frontend/src/guide/flows.js`，导出 `GUIDE_VERSION`（数字）与 `GUIDE_FLOWS`（数组）。每个流程 MUST 含 `key`、`title`、`desc`、`permission`、`auto`、`steps`；每个步骤 MUST 含 `route`、`target`、`title`、`desc`、`placement`，可选 `permission`。`placement` 取值 MUST 限定为 `top` / `bottom` / `left` / `right`。

#### Scenario: 新增一条引导流程
- **WHEN** 业务在 `GUIDE_FLOWS` 追加一条流程并配上步骤
- **THEN** 该流程可被「重看引导」入口与 `useGuide().start(key)` 直接启动，无需改动引擎代码

#### Scenario: 升版本让所有账号重新引导
- **WHEN** 维护者把 `GUIDE_VERSION` 从 1 改为 2
- **THEN** 所有账号此前的「已看过」记录失效，下次进入重新自动启动

### Requirement: 三个业务接入点

基座 MUST 提供且仅要求三个接入点：`<GuideTour />`（全局挂载一次，负责渲染）、`<PageGuideButton />`（页面右上「重看引导」，列出当前路由可用的流程）、`useGuide()` 返回的 `start(key)`（代码触发）。

#### Scenario: 全局只挂一次
- **WHEN** 应用启动
- **THEN** `App.vue` 中只存在一个 `<GuideTour />` 实例，页面级不重复挂载

#### Scenario: 当前页无可用流程
- **WHEN** 用户所在路由没有任何流程步骤、或流程全部因权限被过滤
- **THEN** 「重看引导」按钮不渲染，而不是渲染一个点开为空的按钮

### Requirement: 遮罩高亮与视觉指示

引导进行时 MUST 渲染遮挡全屏的深色遮罩并在目标元素位置挖洞，目标周围 MUST 有可辨识的聚光灯边框，并 MUST 有手指指示图形；手指朝向 MUST 随步骤 `placement` 旋转以指尖指向目标。

#### Scenario: 目标位于下方需要气泡在上
- **WHEN** 某步骤 `placement: 'top'`
- **THEN** 气泡出现在目标上方，手指位于气泡与目标之间且指尖朝下指向目标

#### Scenario: 窄屏下不越界
- **WHEN** 视口宽度小于气泡所需宽度（如移动端 375px）
- **THEN** 气泡宽度收敛到视口内且左右留边，手指与气泡均不出界

### Requirement: 气泡交互

气泡 MUST 提供上一步、下一步/完成、跳过、进度指示（形如 `3/7`），并 MUST 支持 Esc 关闭并记录为已看过。最后一步的「下一步」MUST 变为「完成」。

#### Scenario: 逐步前进与回退
- **WHEN** 用户点击「下一步」再点击「上一步」
- **THEN** 步骤索引正确加减，进度指示随之更新，且不会回到已被跳过的步骤

#### Scenario: 按 Esc 退出
- **WHEN** 引导进行中用户按下 Esc
- **THEN** 遮罩与气泡立即消失，当前流程记为已看过，页面不残留任何遮罩元素

### Requirement: 点击空白前进与目标出现等待

点击遮罩任意空白区域 MUST 等价于「下一步」。步骤声明了不同的 `route` 时，引擎 MUST 先触发路由跳转，再等待该步骤目标出现后才定位；等待超时 MUST 视为该步跳过，不得停留在空白高亮上。页面滚动与窗口 resize MUST 重算高亮与气泡位置。

#### Scenario: 跨页面引导
- **WHEN** 第 2 步的 `route` 与当前路由不同
- **THEN** 引擎跳转到该路由，待目标元素出现后再定位并展示气泡

#### Scenario: 页面内容很长时滚动
- **WHEN** 用户在引导中滚动页面
- **THEN** 高亮洞与气泡跟随目标重新定位，不出现错位

### Requirement: 已看过状态记忆

引擎 MUST 以 `userId + GUIDE_VERSION` 为维度记录已看过的流程，同一台机器上不同账号的进度 MUST 互不干扰。存储不可用（隐私模式、写入抛错）时 MUST 退化为内存标记且不报错。引导进行中未完成的流程 MUST NOT 被记为已看过，除非用户主动跳过或按 Esc。

#### Scenario: 多账号互不干扰
- **WHEN** 账号 A 已完成引导后退出，账号 B 登录
- **THEN** 账号 B 首次进入仍会自动启动引导

#### Scenario: 隐私模式写入失败
- **WHEN** `localStorage.setItem` 抛出异常
- **THEN** 引导照常运行，本次会话内不再重复自动弹出，且控制台不出现未捕获异常

### Requirement: 权限双重过滤

流程级 `permission` 不满足时 MUST 不展示该流程；步骤级 `permission` 不满足时 MUST 跳过该步骤，且被跳过的步骤 MUST NOT 计入进度总数。`permission` MUST 支持字符串或数组（任一满足即通过）。

#### Scenario: 无权限步骤被跳过
- **WHEN** 一条 5 步流程中第 3 步要求 `users:delete` 而当前账号没有该权限
- **THEN** 引导只走 4 步，进度显示为 `1/4` 起算，绝不出现 `3/5` 的空洞

#### Scenario: 流程级无权限
- **WHEN** 流程声明 `permission: 'orders:view'` 而当前账号无此权限
- **THEN** 「重看引导」列表里不出现该流程，自动引导也不会启动它

### Requirement: 锚点缺失的健壮性

任一目标锚点在页面中不存在（被删、被权限隐藏、异步未渲染且等待超时）时，引擎 MUST 跳过该步继续后续步骤，MUST NOT 抛出未捕获异常，MUST NOT 渲染无目标的全屏纯遮罩。

#### Scenario: 中途删掉某个锚点
- **WHEN** 某页面删除了一个 `data-tour` 元素，流程仍引用它
- **THEN** 引导自动少一步并正常走完剩余步骤，不报错、不卡死

### Requirement: 引导内容配套校验

项目 MUST 提供 `scripts/smoke-guide.mjs`，以一条命令校验：每个步骤的 `route` 能映射到真实页面文件、`target` 在该页面文件中以 `data-tour` 存在、`permission` 已在后端权限表登记；并 MUST 提供 `backend/internal/guard/guide_flow_test.go` 作为会红的静态护栏（流程 key 唯一、权限码 ⊆ 后端登记码、校验脚本存在）。`Makefile` MUST 暴露 `make smoke-guide`。

#### Scenario: 写了不存在的锚点
- **WHEN** 流程引用了页面里并不存在的 `target`
- **THEN** `node scripts/smoke-guide.mjs` 以非 0 退出并列出缺失的 route/target

#### Scenario: 权限码写错
- **WHEN** 流程声明了后端未登记的权限码（如 `order:view`）
- **THEN** `make test` 中的 guard 护栏失败，指出未登记的权限码
