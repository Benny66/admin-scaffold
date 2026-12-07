# 数据权限基座（Data Scope）

## Why

当前基座只有「菜单权限 / 操作权限」这一层 RBAC：`middleware.PermissionRequired("<资源>:<动作>")` 只能回答「这个用户有没有资格调用这个接口」，回答不了「他能看到哪些行」。

后果是明确的业务缺陷与安全缺口：

- 任何持有 `users:view` 的用户都能列出**全公司**所有用户。资源越敏感，这个洞越大。
- 每个业务模块要自己写一套「部门过滤 / 只看自己」逻辑，写法互不相同、无法复用，且极易漏写（漏写 = 静默全量，没有任何红灯）。
- 业务方接入时没有统一抽象：新人只知道「要隔离」，不知道隔离逻辑该写在 controller、service 还是 middleware。

本次在**保留并兼容现有菜单/操作权限控制**的前提下，补上第二层——行级数据范围（data scope）——并以可复用基座的形式提供，供后续业务模块低成本接入。

## What Changes

**新增能力（不替换任何现有机制）**

1. **最小组织架构**：新增 `departments` 表（多级树，`parent_id` + 下级递归）与 `User.dept_id`。部门维护页归入现有「系统管理」分组。
2. **数据范围规则**：新增 `data_scope_rules` 表（角色 × 资源 × 档位）与 `data_scope_rule_departments` 关联表（`custom` 档的部门集合）。规则挂在 **Role** 上，一个角色一套范围；用户多角色时**取并集**。
3. **范围解析与注入**：新增 `middleware.DataScope(resource)` 中间件（在 `PermissionRequired` 之后），把「已解析好的范围」放进 gin context；新增 `services.ApplyDataScope(db, scope, cols)` 把范围组合成 GORM 查询条件。两者之间有明确的 controller 透传契约。
4. **示范接入**：把 `users` 模块（列表 + 单条详情）接上数据权限，作为业务接入的标准答案。
5. **配置界面**：角色编辑弹窗内增加「数据范围」配置（`custom` 时选部门树多选）；用户表单增加「所属部门」；新增部门维护页。
6. **护栏**：新增 guard 测试，把「列出了 `:view` 权限码的 GET 路由必须挂 `DataScope` 中间件」编译成会红的静态检查——防止新模块接入时漏挂中间件导致静默全量。

**明确不做（Non-Goals，详见 design）**

- 不做写/删的行级校验（写越权仍由现有 `<资源>:<动作>` 权限码拦截）。
- 不改动前端菜单可见性机制（`router/index.js` 的 `meta.permission` + `appStore.hasPermission`）与 `Layout.vue` 菜单派生逻辑。
- 不新增独立的「数据权限」顶级菜单。
- 不引入跨库递归 CTE、不引入部门闭包表/物化路径。
- 不做范围缓存（每次请求现算）。
- 不引入任何新的第三方依赖（`deps.yaml` 不变）。

## Capabilities

### New Capabilities

- `data-scope`：数据范围档位语义、规则模型与多角色并集、每请求现算、中间件与查询注入的分层契约、默认放行/管理员直通/空集边界、越权响应口径、业务接入约定。
- `department-hierarchy`：多级部门树结构、维护接口与权限码、部门与用户归属关系、以及部门树对「本部门及下级」递归展开的支撑。

### Modified Capabilities

（无。本次不修改任何既有主规格的需求——既有菜单权限、RBAC 接线、响应协议全部原样保留，本能力是叠加在其上的第二层。）

## Impact

**后端（Go / Gin / GORM）**

- 新增：`models/department.go`、`models/data_scope.go`、`services/department_service.go`、`services/datascope_service.go`、`services/datascope_scope.go`、`controllers/department.go`、`middleware/datascope.go`、`internal/guard/datascope_wiring_test.go`
- 修改：`models/user.go`（加 `DeptID`）、`database/database.go`（AutoMigrate + 4 个新权限码）、`router/router.go`（部门路由 + `DataScope` 中间件挂载）、`services/user_service.go` / `controllers/user.go`（示范接入）
- 数据库：SQLite 与 MySQL 双支持，新增 3 张表；`users` 表加一列 + 索引

**前端（Vue 3 / Element Plus）**

- 新增：`frontend/src/views/system/dept/index.vue`
- 修改：`frontend/src/api/index.js`、`frontend/src/router/index.js`（`system` 分组加叶子）、`frontend/src/views/system/role/index.vue`、`frontend/src/views/system/user/index.vue`

**权限码新增**（MUST 注册进 `initBaseData` 的 `【gen:permissions】` 块，否则 `Test_PermissionCodesRegisteredInBaseData` 红）

- `departments:view` / `departments:create` / `departments:edit` / `departments:delete`
- 角色数据范围的读写复用既有 `roles:view` / `roles:edit`，不新增码

**依赖**：无新增（`deps.yaml` 不变）

**兼容性**：未配置数据范围规则的普通用户行为与改动前完全一致（默认全量放行）；`is_admin` 无条件全量。故本变更对存量用户**零功能回归**。

**验收**：`make test`（含新增护栏）、`make lint`、`make smoke`（扩展数据权限断言）、`frontend` `npm run build`。
