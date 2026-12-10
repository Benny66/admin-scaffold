# demo-mode Specification

## Purpose

TBD - created by archiving change add-demo-mode. Update Purpose after archive.

## Requirements

### Requirement: 演示模式 SHALL 由配置开关控制

系统 SHALL 提供 `demo.enabled`（`config.yaml`）配置项，并允许环境变量 `BASE_BACKEND_DEMO` 覆盖，默认 MUST 为关闭。开启时启动日志 MUST 打印可识别的「演示模式」提示；关闭时 MUST NOT 改变任何现有行为。

#### Scenario: 配置文件开启演示模式
- **WHEN** `config.yaml` 中 `demo.enabled: true` 且后端启动
- **THEN** 启动日志出现「演示模式已开启」，写操作按第 2 条规则被拦截

#### Scenario: 环境变量覆盖
- **WHEN** 配置为关闭，但启动时设置 `BASE_BACKEND_DEMO=true`
- **THEN** 进程按演示模式运行

#### Scenario: 默认关闭
- **WHEN** 配置与环境变量均未设置
- **THEN** 所有写操作表现与改动前一致，不受任何新增限制

### Requirement: 演示模式 MUST 按资源与写方法拦截

演示模式下，所有需要登录的写请求 SHALL 按下表处理：

| 资源段 | GET | POST | PUT / PATCH | DELETE |
| --- | --- | --- | --- | --- |
| `users` / `roles` / `permissions` / `departments` / `logs` | 放行 | 拦截 | 拦截 | 拦截 |
| `dict` | 放行 | 放行 | 拦截 | 拦截 |
| 其他（业务模块） | 放行 | 放行 | 放行 | 拦截 |
| `auth/password` | — | — | 拦截 | — |
| `auth/logout` | — | 放行 | — | — |

#### Scenario: 系统管理只读
- **WHEN** 演示模式下 `POST /api/users`、`PUT /api/roles/1`、`DELETE /api/departments/1`
- **THEN** 均返回 HTTP 423，响应消息说明「演示模式：系统管理仅支持查看」

#### Scenario: 字典可增不可删
- **WHEN** 演示模式下 `POST /api/dict/types` 与 `PUT /api/dict/items/1`
- **THEN** 新增放行，更新返回 HTTP 423

#### Scenario: 业务数据可增改不可删
- **WHEN** 演示模式下业务模块的 `POST` / `PUT` 与 `DELETE`
- **THEN** 新增与更新放行，删除返回 HTTP 423

#### Scenario: 演示账号密码不可修改
- **WHEN** 演示模式下任何账号请求 `PUT /api/auth/password`
- **THEN** 返回 HTTP 423，消息说明演示模式不允许修改密码

#### Scenario: 退出登录仍可用
- **WHEN** 演示模式下请求 `POST /api/auth/logout`
- **THEN** 放行并正常退出，不得被拦截

### Requirement: 拦截响应 SHALL 可被现有前端直接提示

拦截响应 MUST 使用 HTTP 423 且 body 中包含可读中文 `message`，使三端共享请求工厂（`packages/shared/src/request.js`）在 `status < 200 || >= 300` 分支直接把原因提示给用户，前端 MUST NOT 需要改动。

#### Scenario: 前端点击删除
- **WHEN** 演示模式下用户在页面点击删除并在确认框确认
- **THEN** 请求返回 423，页面弹出「演示模式：……」提示，按钮无需预先隐藏

#### Scenario: 与权限失败可区分
- **WHEN** 普通账号因缺少权限码被拒
- **THEN** 仍返回 HTTP 403「没有权限执行此操作」，不得与演示模式的 423 混用

### Requirement: 系统信息 SHALL 暴露演示模式标识

`GET /api/system/info` SHALL 返回布尔字段 `demo_mode`，值为当前是否处于演示模式，供前端识别与后续埋点使用。

#### Scenario: 查询系统信息
- **WHEN** 演示模式开启时请求 `/api/system/info`
- **THEN** 响应 `data.demo_mode` 为 `true`；关闭时为 `false`

### Requirement: 演示模式 SHALL 对新模块自动生效

所有需要登录的路由 MUST 注册在 `protected` 路由组下，使 `DemoGuard` 无需逐个接线即生效；新增业务模块 MUST NOT 自建绕过通道（另起中间件、直接注册到 `api` 组、或在前端自行放行）。

#### Scenario: 新增一个业务模块
- **WHEN** 开发者用 `make gen name=<模块名>` 生成模块并在 `protected` 组注册路由
- **THEN** 其 DELETE 在演示模式下自动被拦截，无需额外代码

#### Scenario: 路由绕开 protected
- **WHEN** 某路由直接注册在 `api` 组且含写方法
- **THEN** 视为违反根宪法第 7 节，代码评审必须拒绝

### Requirement: 演示模式 SHALL 可一条命令复验

项目 SHALL 提供 `middleware/demo_test.go`（进 `make test`）与 `scripts/smoke-demo-mode.sh`（`make smoke-demo`），后者启动真实服务、登录后逐条验证拦截矩阵。

#### Scenario: 运行单测
- **WHEN** 执行 `cd backend && go test ./middleware/`
- **THEN** 矩阵用例全部通过

#### Scenario: 运行冒烟脚本
- **WHEN** 执行 `make smoke-demo`
- **THEN** 脚本以演示模式起服务，校验 `GET 200 / 系统管理写 423 / 字典增 200 改 423 / 业务删 423 / 改密码 423 / 登出 200` 后清理进程，退出码为 0
