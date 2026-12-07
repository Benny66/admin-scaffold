# department-hierarchy Specification

## Purpose

TBD - created by archiving change add-data-scope-permission. Update Purpose after archive.

## Requirements

### Requirement: 多级部门树结构与字段定义

系统 MUST 提供最小组织架构模型，以单表自引用表达**多级**（非单层父子）部门树。

`departments` 表 MUST 包含下列字段（Go 结构体 `models.Department`，内嵌 `models.BaseModel`，JSON tag 为 snake_case）：

| 字段 | 类型 | GORM tag | 说明 |
|---|---|---|---|
| `id` | uint | `primarykey` | 主键（来自 BaseModel） |
| `created_at` / `updated_at` | time.Time | — | 来自 BaseModel |
| `name` | string | `size:50;not null` | 部门名称 |
| `parent_id` | uint | `index;not null;default:0` | 上级部门 id，**0 表示根部门** |
| `leader` | string | `size:50` | 负责人 |
| `phone` | string | `size:20` | 联系电话 |
| `email` | string | `size:100` | 邮箱 |
| `sort` | int | `default:0` | 同层排序 |
| `status` | int | `default:1` | 1 启用 / 0 禁用 |

约束：

- `parent_id` MUST 建立索引（树查询与子树展开都按 `parent_id` 过滤）。
- 树深度 MUST NOT 被硬编码限制，任意层级均合法。
- 写入时 MUST 拒绝把某部门挂到**自身或自身的任意下级**之下（会形成环）。成环检测 MUST 在服务层完成并返回可读错误，MUST NOT 依赖数据库约束。
- `0` MUST 只作为「根」的标记使用，MUST NOT 被当作一个真实部门 id。

#### Scenario: 建立三级部门树

- **WHEN** 依次创建「总公司」（未指定上级）、「研发部」（上级=总公司）、「前端组」（上级=研发部）
- **THEN** 三行均落库成功，总公司 `parent_id = 0`，研发部 `parent_id = 总公司.id`，前端组 `parent_id = 研发部.id`

#### Scenario: 拒绝把部门挂到自己的下级之下

- **WHEN** 把「总公司」的 `parent_id` 改为「前端组」的 id（前端组是总公司的下级）
- **THEN** 返回 HTTP 200、响应体 `code=400` 与可读错误信息，数据库中的 `parent_id` 保持原值

### Requirement: 部门维护接口与权限码

部门维护 MUST 提供下列接口，并按既有约定挂 RBAC 权限码（权限码 MUST 注册进 `database/database.go` 的 `initBaseData` 权限声明块）：

| 方法与路径 | 权限码 | 说明 |
|---|---|---|
| `GET /api/departments/tree` | `departments:view` | 返回完整部门树（嵌套 `children`） |
| `POST /api/departments` | `departments:create` | 创建部门 |
| `PUT /api/departments/:id` | `departments:edit` | 更新部门 |
| `DELETE /api/departments/:id` | `departments:delete` | 删除部门 |

- 树接口 MUST 一次返回全量部门并已组装成嵌套结构（节点含 `children` 数组），前端不得自行多次请求拼接。
- 删除 MUST 有保护：存在下级部门、或存在 `dept_id` 指向该部门的用户时，MUST 拒绝删除并返回 HTTP 200、响应体 `code=400` 与指明原因的消息。
- 部门维护接口的写权限 MUST 只由上述权限码判定，MUST NOT 施加行级写校验（写越权按权限码拦截，见 proposal 的读写边界）。
- 缺少对应权限码时 MUST 返回 HTTP 403、响应体 `code=403`。

#### Scenario: 树接口返回已组装的嵌套结构

- **WHEN** 持有 `departments:view` 的请求 `GET /api/departments/tree`
- **THEN** 返回 HTTP 200、响应体 `code=200`，`data` 为数组，根节点含 `children`，三级结构在单次响应中完整呈现

#### Scenario: 创建与编辑部门

- **WHEN** 分别提交 `POST /api/departments`（带 name/parent_id）与 `PUT /api/departments/:id`（改名）
- **THEN** 返回 HTTP 200、响应体 `code=200`，后续树接口反映新名称与新的上级关系

#### Scenario: 存在下级部门时拒绝删除

- **WHEN** 删除「研发部」（其下有「前端组」）
- **THEN** 返回 HTTP 200、响应体 `code=400`，消息指明仍有下级部门，该部门未被删除

#### Scenario: 存在归属用户时拒绝删除

- **WHEN** 删除某部门，该部门下有 2 个用户的 `dept_id` 指向它
- **THEN** 返回 HTTP 200、响应体 `code=400`，消息指明仍有用户归属该部门，该部门未被删除

#### Scenario: 缺少部门权限码

- **WHEN** 用户无 `departments:create` 权限码却提交 `POST /api/departments`
- **THEN** 返回 HTTP 403、响应体 `code=403`

### Requirement: 部门与用户归属关系

`models.User` MUST 新增 `dept_id` 字段（`uint`，`gorm:"index;not null;default:0"`，JSON tag `dept_id`），语义为「该用户所属部门 id；0 表示未归属任何部门」。

- 用户创建与更新接口 MUST 接受 `dept_id`，并在用户详情与列表中回显部门信息（列表行 MUST 能显示部门名，不得只给 id）。
- `dept_id` MUST 只影响该用户**自身作为范围主体**时的可见范围，MUST NOT 改变其权限码集合。
- 未设置 `dept_id` 的存量用户 MUST 保持 `dept_id = 0`，其数据范围行为按 `data-scope` 规格的「默认放行、管理员直通与空集边界」处理。

#### Scenario: 创建用户时指定部门并在列表回显

- **WHEN** 管理员创建用户时传 `dept_id = 研发部.id`，随后请求用户列表
- **THEN** 该用户响应中 `dept_id` 为研发部 id，列表行可读出部门名「研发部」

#### Scenario: 修改用户部门立即影响其可见范围

- **WHEN** 用户 U 的 `dept_id` 从部门 A 改为部门 B，U 用原 token 再次请求接入后的列表接口且其规则档位为 `dept`
- **THEN** 列表按部门 B 过滤

### Requirement: 部门树对「本部门及下级」递归展开的支撑

`dept_and_child` 档 MUST 支持任意层级的子树展开，且 MUST 在 SQLite 与 MySQL 上使用**同一份实现**，MUST NOT 依赖某一数据库的递归 CTE。

实现 MUST 为：一次读取 `departments` 的 `id` 与 `parent_id` 两列（全表），在 Go 内存中按 `parent_id` 建邻接索引，再做广度优先遍历收集子树 id 集合；遍历 MUST 带 visited 集合，遇脏数据成环时 MUST 终止而非死循环。

- `0`（根标记）MUST NOT 进入结果集合。
- 遍历到 `status = 0`（禁用）的部门时 MUST 仍继续向下展开（禁用只表示不可在界面上选用，不改变既有归属的行可见性），此行为 MUST 在实现中显式注释。

#### Scenario: 多级子树展开返回全部后代 id

- **WHEN** 部门树为 A → B → C → D，请求者部门为 A，规则档位为 `dept_and_child`
- **THEN** 允许的部门 id 集合为 `{A, B, C, D}`（含任意深度后代），列表包含这四个部门的记录

#### Scenario: 脏数据成环时不死循环

- **WHEN** 数据库中人为造成 P1.parent=P2、P2.parent=P1 的环，请求者部门为 P1，档位为 `dept_and_child`
- **THEN** 请求在有限时间内返回（HTTP 200、`code=200`），允许集合为环内可达的部门 id，进程不挂死
