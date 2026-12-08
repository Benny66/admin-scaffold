# 变更状态

mode: fast
档位: S
形态: 移动端（H5）样式引入（mobile/src/main.js 单文件）
技术栈: Vue3 + Vite 5 + Vant 4（移动端按需注册用 @vant/auto-import-resolver）
验收方式: dev 下用过期 token 触发 401、用错误参数触发 toast，浏览器截图确认有遮罩/卡片/按钮样式；`npm run build` 产物 CSS 含 `van-dialog` / `van-toast`；`make lint` 通过
更新: 2026-12-08

## 现象与根因

现象：移动端登录过期时弹出的「登录已过期，请重新登录」完全没样式——没有遮罩、没有白色卡片、没有按钮样式，只剩左下角几行裸文字。（`showToast` 的提示同理。）

根因（已实测复现）：
1. 移动端用 `unplugin-vue-components` + `VantResolver` 做按需引入，它只在**模板里出现 `<van-*>` 标签**时才注入该组件的样式；
2. 但 `showToast` / `showConfirmDialog` 是**函数式调用**（`utils/request.js`、`Login.vue`、`Mine.vue`），模板里根本没有对应标签，样式从未被引入；
3. 于是 dialog/toast 的结构能渲染出来，但其 CSS（含 overlay 遮罩、popup、button、图标）全部缺失。

## 决策

在入口 `mobile/src/main.js` 显式引入函数式组件样式：

```js
import 'vant/es/toast/style'
import 'vant/es/dialog/style'
```

依据：
- `vant/es/dialog/style` 自带 overlay / popup / button / icon / loading 依赖，不用逐个补；
- 放在入口只加载一次，`Login.vue`、`Mine.vue`、`utils/request.js` 三处 toast 与 401 弹窗同时覆盖；
- 不改成 `import 'vant/lib/index.css'` 全量样式：那样会和 resolver 已注入的按需样式重复，等于把按需引入做废掉。

不做什么：
- 不动 `VantResolver` 配置（模板组件的按需样式仍由它负责）；
- 不动 401 的交互逻辑（去重、跳登录仍按 `packages/shared/src/request.js` 的工厂契约）。

推断口径（待确认）：
1. 后续若新增其它函数式 API（`showNotify` / `showImagePreview`），需在同一处补对应 `style` 引入；已在注释里写明。

## 闸门

- 用户原话「移动端当登录过期的时候，那个弹窗的样式有问题，根本就没有样式需要修改」——单点修复，只改样式引入。
- 只改 `mobile/src/main.js` 一个文件。

## 进度

已实现 → 已验证 → 待归档。

## 验收（2026-12-08）

结论：**通过**。

- 构建（验官）：`cd mobile && npm run build` 退出码 0；产物 `dist/assets/index-CcnkhKM-.css` 同时包含 `van-dialog` 与 `van-toast` 规则，说明生产包不再缺样式。`make lint`（go vet + 三端 eslint）退出码 0。
- 逻辑（验官）：`make smoke-mobile` 退出码 0——扫描 18 个文件，识别出 toast / dialog 两类函数式组件，两者样式均已引入；负例删掉 `vant/es/dialog/style` 后脚本报红 1 项，恢复后全绿。
- 交互（验官，浏览器实测）：dev（`VITE_API_BASE=http://127.0.0.1:8081`，port 5175）下用伪造 token 调 `PUT /auth/password` 触发 401：
  - 修复前：`提示 / 登录已过期，请重新登录 / 取消 确认` 在左下角排成裸文字，无遮罩、无卡片、无按钮样式（复现用户反馈）；
  - 修复后：半透明遮罩 + 白色圆角卡片 + 标题/正文层级 + 取消/确认两个带样式的按钮，点确认回到 `/login`。
- 视觉（验官，截图）：401 弹窗与接口报错 toast 均正常；toast 为深色圆角胶囊、白色文字、居中显示。
- 不在范围：小程序端 401 用 `uni.showModal`（系统原生弹窗），无同类问题，未改动。
- 证据日志：`/tmp/wb-mobile.log`（dev 启动日志）、截图见对话记录。
