## Why

基座常被拿去给客户做在线演示：部署一份、给个 admin 账号，让人随便点。但当前没有「只给看不给改」的开关——演示者一旦手滑，演示数据就被改乱、删干净，下次演示得重新初始化数据库。更糟的是 admin 密码能被改掉，演示账号直接失效。

同时，这条规则必须对「下一次开发」生效：新加的业务模块不能因为作者不知道有演示模式就绕过拦截。所以除了配置与中间件，还要把约束写进根宪法 `AGENTS.md`。

## What Changes

- 新增配置 `demo.enabled`（`config.yaml`）+ 环境变量 `BASE_BACKEND_DEMO` 覆盖，默认关闭。开启后启动日志明确打印「演示模式已开启」。
- 新增 `middleware/demo.go`：按「资源段 + HTTP 方法」拦截写操作，挂在 `protected` 组，所有需登录的接口自动受保护。
- 拦截矩阵：系统管理（users / roles / permissions / departments / logs）**只读**；字典（dict）**可新增、不可删**；其余业务**可新增与更新、不可删除**；`PUT /auth/password` 一律禁止；`POST /auth/logout` 必须放行。
- 拦截响应统一为 HTTP 423 + 可读中文原因，三端共享请求工厂无需改动即可把原因 toast 出来（保留按钮、点击提示）。
- `GET /api/system/info` 增加 `demo_mode` 字段，供前端后续做标识或埋点。
- 新增 `middleware/demo_test.go` 覆盖拦截矩阵；新增 `scripts/smoke-demo-mode.sh`（`make smoke-demo`）跑真实服务端到端验证。
- 根 `AGENTS.md` 新增第 7 节「演示模式」：新路由必须挂 `protected` 组、删除语义必须走统一拦截、不得在前端自建绕过通道。

## Capabilities

### New Capabilities

- `demo-mode`: 演示模式开关、写操作拦截矩阵、拦截响应口径，以及保证新模块自动受保护、前端保留按钮点击提示的约束。

### Modified Capabilities

- 无（`lookup-fields`、`mobile-workbench` 等不受影响）

## Impact

- 后端：`config/config.go`、`config/config.example.yaml`、`middleware/demo.go`（新增）、`middleware/demo_test.go`（新增）、`router/router.go`、`controllers/system.go`。
- 部署：`backend/config.yaml` 增加 `demo` 段（默认 `enabled: false`）。
- 前端/移动端/小程序：**零代码改动**（423 分支由共享请求工厂透出 message）。
- 规范与工具：根 `AGENTS.md` 第 7 节、`scripts/smoke-demo-mode.sh`、`Makefile` 的 `smoke-demo`。
