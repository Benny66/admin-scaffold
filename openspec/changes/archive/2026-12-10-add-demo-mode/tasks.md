## 1. 配置开关

- [x] 1.1 `config/config.go`：新增 `DemoConfig{Enabled}`、`GlobalConfig.Demo` 默认 `false`、yaml 反序列化、`BASE_BACKEND_DEMO` 覆盖（1/true/yes 视为开）
- [x] 1.2 启动日志打印「演示模式已开启 / 关闭」
- [x] 1.3 `config/config.example.yaml` 与 `backend/config.yaml` 增加 `demo` 段（默认关闭，附用途说明）

## 2. 拦截中间件

- [x] 2.1 `middleware/demo.go`：`DemoGuard()`，资源段 + 方法矩阵；系统管理只读集合、`dict` 允许 POST、其余仅拦 DELETE；`auth/password` 拦、`auth/logout` 放行
- [x] 2.2 拦截统一返回 HTTP 423 + 可读中文 `message`（按三类原因区分文案）
- [x] 2.3 `router/router.go`：`protected` 组在 `JWTAuth` 之后挂 `middleware.DemoGuard()`

## 3. 对外标识

- [x] 3.1 `controllers/system.go`：`/system/info` 返回 `demo_mode` 布尔值

## 4. 规范

- [x] 4.1 根 `AGENTS.md` 新增第 7 节「演示模式」：开关、拦截矩阵、新路由必须挂 `protected`、破坏性 POST 必须登记、前端不自建绕过

## 5. 验证

- [x] 5.1 `middleware/demo_test.go`：矩阵用例（系统管理写 423、字典 POST 200/PUT 423、业务 DELETE 423、改密码 423、登出放行、GET 全放行、关闭时全放行）
- [x] 5.2 `scripts/smoke-demo-mode.sh` + `make smoke-demo`：真实进程登录后逐条验证并清理
- [x] 5.3 跑 `make test`、`make lint`、`make smoke-mobile`，浏览器实测「点删除 → 提示演示模式」
