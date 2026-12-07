# data-scope Specification

## Purpose

TBD - created by archiving change add-data-scope-permission. Update Purpose after archive.

## Requirements

### Requirement: 数据范围档位与语义

数据范围档位 MUST 恰好为下列五个取值之一，且每个取值的语义 MUST 如下表定义（写入 `data_scope_rules.scope`）：

| 取值 | 语义（目标行可见的判定） |
|---|---|
| `all` | 目标行归属的部门与归属人**不参与判定**，不做任何行级过滤 |
| `dept_and_child` | 目标行归属部门 = 请求者的部门，**或** 属于请求者部门的任意层级下级部门 |
| `dept` | 目标行归属部门 = 请求者的部门（**不含**下级） |
| `self` | 目标行归属人 = 请求者本人 |
| `custom` | 目标行归属部门 ∈ 规则上配置的部门集合（**精确匹配，不含这些部门的下级**） |

「归属部门」「归属人」对某个具体资源由接入方声明列映射（见「业务接入约定」需求），未声明该维度时该维度不产生任何放行来源。

规则表中出现五个取值之外的档位时 MUST 按**空集**（不放行任何行）处理，MUST NOT 降级为 `all`——档位值是配置面输入，不得 fail-open。

#### Scenario: all 档不加任何行级过滤

- **WHEN** 某角色规则档位为 `all`，用户仅持有该角色，调用接入后的列表接口
- **THEN** `GET /api/users` 返回 HTTP 200、响应体 `code=200`，`list` 与 `total` 等于未接数据权限时的全量结果

#### Scenario: dept 档只命中本部门不含下级

- **WHEN** 部门树为 A(1) → B(2) → C(3)，请求者部门为 B，规则档位为 `dept`
- **THEN** 列表只包含部门为 B 的用户，不含 A 与 C 的用户

#### Scenario: dept_and_child 档命中本部门及全部下级

- **WHEN** 部门树为 A(1) → B(2) → C(3)，请求者部门为 A，规则档位为 `dept_and_child`
- **THEN** 列表包含部门为 A、B、C 的用户（多级递归，非仅直接下级）

#### Scenario: self 档只命中本人

- **WHEN** 用户 X（id=7）仅持有规则档位为 `self` 的角色
- **THEN** 列表只包含 id=7 这一个用户，`total` 为 1

#### Scenario: custom 档精确匹配所配部门且不含下级

- **WHEN** 规则档位为 `custom` 且配置了部门 B（B 有下级 C），请求者部门为 A
- **THEN** 列表包含部门为 B 的用户，不含部门为 C 的用户，也不含部门为 A 的用户

#### Scenario: 未知档位取值不放行

- **WHEN** 数据库中某角色规则的 `scope` 值为 `dept_all`（不在五个取值内），用户仅持有该角色
- **THEN** 列表返回 HTTP 200、响应体 `code=200` 且 `list` 为空数组、`total` 为 0

### Requirement: 规则按角色挂载且多角色取并集

数据范围规则 MUST 以「角色 × 资源」为键存储：`data_scope_rules` 表对 `(role_id, resource)` 建立唯一索引，同一角色同一资源至多一条规则。

`resource` 字段 MUST 保留以备后续按资源细分，本期配置界面 MUST NOT 暴露该字段；本期写入的 `resource` 值 MUST 为 `*`（语义：该角色的默认范围，作用于该角色接入的全部资源）。

解析顺序 MUST 为：先取该用户的全部角色中 `resource` 等于目标资源或等于 `*` 的规则，同一角色若两者都存在，MUST 以目标资源的专属规则为准（`*` 规则被该角色覆盖）。

用户持有多个角色时，解析结果 MUST 是**各角色放行来源的并集**，MUST NOT 只取「最宽的那一档」：

- 任一角色为 `all` 时，结果 MUST 直接短路为不受限（这是「最宽者生效」唯一的形式化含义）。
- 其余情况下 MUST 逐档转换成放行来源集合后求并集。理由：`custom` 与 `dept` 档的集合互不可比（配了部门 3 的角色与配了部门 5 的角色谁更宽没有定义），且 `self` 与 `dept` 是两个正交维度，只取一档会无理由缩小用户可见范围。

#### Scenario: self 与 dept 两角色并集

- **WHEN** 用户同时持有角色 R1（档位 `self`）与 R2（档位 `dept`，请求者部门为 B）
- **THEN** 列表返回「本人 + 部门为 B 的全部用户」的并集，两个来源同时生效

#### Scenario: 任一角色为 all 即不受限

- **WHEN** 用户持有角色 R1（档位 `dept`）与 R2（档位 `all`）
- **THEN** 列表返回全量结果，`total` 等于全表计数

#### Scenario: custom 与 dept 两角色并集而非取一档

- **WHEN** 用户持有 R1（档位 `custom`，配置部门 3）与 R2（档位 `dept`，请求者部门 5）
- **THEN** 列表包含部门 3 与部门 5 的用户，不因「取最宽档」而丢失其中任一部分

#### Scenario: 资源专属规则覆盖默认规则

- **WHEN** 角色 R 同时存在 `resource='*'`（档位 `all`）与 `resource='users'`（档位 `self`）两条规则，目标资源为 `users`
- **THEN** 按 `self` 生效，列表只含本人

#### Scenario: 同一角色同资源不可重复配置

- **WHEN** 对同一角色、同一 `resource` 再次提交范围配置
- **THEN** 覆盖既有规则（upsert 语义）而非插入第二条，`data_scope_rules` 中该校角色该资源的行数始终为 1

### Requirement: 数据范围每次请求从库中现算

数据范围的解析结果 MUST NOT 写入 JWT claim 或任何登录期快照。MUST 在每次受保护请求中由中间件从数据库读取角色、规则与部门树后现算。

因此：修改角色范围配置、调整用户所属部门、新增/移动部门后，已签发的 token MUST 在下一次请求即按新范围生效，MUST NOT 要求用户重新登录。

#### Scenario: 改规则后同一 token 立即生效

- **WHEN** 用户 U 持有 token T，管理员把 U 的角色范围从 `self` 改为 `all`，随后 U 用同一个 token T 再次请求列表
- **THEN** 返回全量结果，无需 U 重新登录

#### Scenario: 改用户部门后同一 token 立即生效

- **WHEN** 用户 U（部门 A）持有 token T 且规则档位为 `dept`，管理员把 U 的部门改为 B，随后 U 用同一个 token T 再次请求列表
- **THEN** 列表按部门 B 过滤，无需重新登录

### Requirement: 范围解析与查询注入的分层契约

数据范围的解析与注入 MUST 遵守下列分层边界，票决于 `backend/CLAUDE.md` 的三层铁律与 `internal/guard/` 的护栏：

- **中间件层**（`middleware/datascope.go`）：`DataScope(resource string)` 解析范围并写入 gin context；MUST NOT 在此层构造 SQL。
- **控制器层**（`controllers/`）：只从 context 取出范围（`middleware.GetDataScope(c)`）并作为参数透传给 service；MUST NOT 读取/操作 GORM。
- **服务层**（`services/`）：`ApplyDataScope(db, scope, cols)` 把范围组合成 GORM 查询条件；MUST NOT 触碰 `gin.Context`。
- **模型层**（`models/`）：只承载数据结构，MUST NOT 写业务方法。

`DataScope` 中间件 MUST 注册在 `PermissionRequired` **之后**（中间件按注册顺序执行）：先判定粗粒度操作权，无权限时直接返回 HTTP 403，MUST NOT 继续解析范围。

范围解析失败（查询角色/规则/部门树出错）MUST 返回 HTTP 200、响应体 `code=500`，MUST NOT 静默降级为不受限。

#### Scenario: 无操作权时先返回 403 且不解析范围

- **WHEN** 用户无 `users:view` 权限码，请求 `GET /api/users`
- **THEN** 返回 HTTP 403、响应体 `code=403`，且不产生范围解析相关的数据库查询

#### Scenario: 解析失败不 fail-open

- **WHEN** 范围解析过程中查询角色或规则失败
- **THEN** 返回 HTTP 200、响应体 `code=500` 与可读错误信息，MUST NOT 返回全量列表

#### Scenario: 分层护栏全部通过

- **WHEN** 执行 `make test`
- **THEN** `Test_ServiceLayerMustNotImportGin`、`Test_ControllerLayerMustNotTouchGORM`、`Test_ControllersMustNotWriteJSONDirectly` 全部通过（新增代码未越层）

#### Scenario: 管理员直通不做规则查询

- **WHEN** `is_admin=true` 的用户请求列表接口（角色上配置了 `self` 档规则）
- **THEN** 返回全量结果，且不查询该用户的角色规则

### Requirement: 默认放行、管理员直通与空集边界

下列三条语义 MUST 同时成立，且不得互相颠倒：

1. `is_admin = true` 的用户 MUST 无条件不受限（在解析阶段直接短路，不读取规则）。
2. 用户**没有任何已配置数据范围规则的角色**时 MUST 不受限（等于现状全量放行）。此条为硬约束：反向取「默认拒绝」会让全部存量非管理员用户的列表立即变空，属于功能回归，禁止改。
3. 用户**有**规则但解析出的放行来源集合为空时 MUST 按空集处理（返回空列表），MUST NOT 退化为不受限。

空集边界的两个具体判定（关键，防越权）：

- 用户 `dept_id = 0`（无部门归属）时，`dept` 与 `dept_and_child` 档 MUST 不产生任何放行来源，MUST NOT 退化为「只看本人」，也 MUST NOT 用 `dept_id = 0` 去匹配（那会命中**全部无部门用户**）。
- 展开部门子树时 MUST 把 `parent_id = 0` 当作「根的标记」而非部门 id，`0` MUST NOT 进入允许的部门 id 集合（否则 `dept_id IN (...,0)` 会命中全部无部门用户）。

#### Scenario: 管理员不受任何规则约束

- **WHEN** `is_admin=true` 的管理员所在的角色规则档位为 `self`
- **THEN** 列表返回全量结果

#### Scenario: 未配置规则的普通用户默认全量

- **WHEN** 普通用户仅持有 `user` 角色，该角色上没有任何数据范围规则
- **THEN** 列表返回全量结果，与改动前的行为完全一致

#### Scenario: 无部门用户的 dept 档为空集

- **WHEN** 用户 `dept_id = 0`，其角色规则档位为 `dept`，系统中存在另外 5 个 `dept_id = 0` 的用户
- **THEN** 列表为空、`total` 为 0，不返回那 5 个用户

#### Scenario: 无部门用户的 dept_and_child 档为空集

- **WHEN** 用户 `dept_id = 0`，其角色规则档位为 `dept_and_child`
- **THEN** 列表为空、`total` 为 0

#### Scenario: 无部门用户的 self 档仍可见自己

- **WHEN** 用户 `dept_id = 0`（id=7），其角色规则档位为 `self`
- **THEN** 列表只含 id=7 的用户

### Requirement: 越权响应的口径

数据范围收窄 MUST 复用既有响应协议（`utils/response.go`），MUST NOT 新增业务错误码。各情形的层次与码值 MUST 如下：

| 情形 | HTTP 状态码 | 响应体 `code` |
|---|---|---|
| 列表接口，结果被范围收窄（含收窄为空） | 200 | 200 |
| 单条详情，记录存在但落在范围外 | 200 | 404 |
| 单条详情，记录不存在 | 200 | 404 |
| 缺少该资源的 `:view` 操作权 | 403 | 403 |
| 范围解析内部错误 | 200 | 500 |

单条详情落在范围外 MUST 与「记录不存在」返回完全相同的响应，MUST NOT 用 403 区分——避免通过状态码差异探测范围外记录的存在性。

#### Scenario: 详情落在范围外与不存在响应一致

- **WHEN** 用户规则档位为 `dept`（部门 B），请求 `GET /api/users/<部门 A 的用户 id>`
- **THEN** 返回 HTTP 200、响应体 `code=404`，与请求一个不存在的 id 的响应完全一致

#### Scenario: 列表收窄为空仍返回成功分页结构

- **WHEN** 范围收窄后无任何可见记录
- **THEN** 返回 HTTP 200、响应体 `code=200`，`data` 为 `{list: [], total: 0, page: N, page_size: M}`，MUST NOT 返回错误码

#### Scenario: 列表 total 与范围一致

- **WHEN** 全表 10 个用户，范围只放行 3 个
- **THEN** `total` 为 3（`total` 必须是收窄后的计数，不得是收窄前的全表计数）

### Requirement: 业务接入约定（可复用契约）

任意业务模块接入数据权限 MUST 只需三处改动，MUST NOT 修改 `models/data_scope.go` 的规则表结构：

1. **路由层**：在该资源所有带 `PermissionRequired("<res>:view")` 的 **GET** 路由上，把 `middleware.DataScope("<res>")` 紧跟在 `PermissionRequired` 之后注册。
2. **控制器层**：调用 service 时把 `middleware.GetDataScope(c)` 作为参数透传。
3. **服务层**：在构造查询处调用 `services.ApplyDataScope(query, scope, services.ScopeColumns{Owner: "<归属人列>", Dept: "<归属部门列>"})`。

资源若没有「归属人」或「归属部门」维度，`ScopeColumns` 对应字段留空即可——该维度不产生放行来源，任一来源成立仍然放行；两维都留空且范围非 `all` 时结果为 `1 = 0`（fail-closed）。

`users` 模块 MUST 作为示范接入：列表 `GET /api/users`（`ScopeColumns{Owner: "users.id", Dept: "users.dept_id"}`）与详情 `GET /api/users/:id` 均按范围收窄。

未接入数据权限的资源 MUST 行为完全不变。

#### Scenario: users 示范接入后列表按范围收窄

- **WHEN** 用户规则档位为 `dept`（部门 B），全表含部门 A 与 B 的用户
- **THEN** `GET /api/users` 只返回部门 B 的用户，`total` 同步为收窄后计数

#### Scenario: users 示范接入后详情按范围收窄

- **WHEN** 用户规则档位为 `dept`（部门 B），请求部门 A 的用户详情
- **THEN** 返回 HTTP 200、响应体 `code=404`

#### Scenario: 未接入的资源行为不变

- **WHEN** 未接入数据权限的 `GET /api/dict/types` 被范围为 `self` 的用户请求
- **THEN** 返回该接口原有的全量结果，不被数据范围影响
