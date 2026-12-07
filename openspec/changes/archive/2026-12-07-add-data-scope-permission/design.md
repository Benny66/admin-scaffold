# 数据权限基座 · 技术设计

## Context

当前基座的鉴权是**单层 RBAC**：

```
User --user_roles--> Role --role_permissions--> Permission(code: "users:view")
```

`middleware.PermissionRequired(code)` 只回答「有没有这个操作权」，`isAdmin` 直接 `next()`。它回答不了「能看到哪些行」。结果是：任何持有 `users:view` 的用户都能列出全公司所有用户；各业务模块若要做行级隔离，只能各写一套、互不复用，且**漏写时完全静默**（没有任何红灯）。

前端菜单可见性由 `router/index.js` 的 `meta.permission` + `appStore.hasPermission(code)` 决定，`Layout.vue` 按此派生菜单。这套机制**本次不动**。

本次新增的是**第二层**：行级数据范围（data scope）。它叠加在既有 RBAC 之上，不替换任何既有机制。

## Goals / Non-Goals

**Goals:**

1. 提供可复用的数据范围基座：档位枚举、规则模型、解析、查询注入，任一层都可被新模块复用而不改结构。
2. 引入最小组织架构（多级部门树 + 用户归属），使「本部门及下级」这类组织型隔离可落地。
3. 让「接入」变成一件只需改三处、且能被静态检查兜住的事；不做针对单一业务的硬编码。
4. 对存量用户**零功能回归**：未配置规则 = 现状全量，`is_admin` 无条件全量。
5. 用 guard 测试把「漏挂中间件 = 静默全量」这个最危险的失效模式变成红灯。

**Non-Goals:**

1. **不做行级写/删校验。** 写越权继续由 `<资源>:<动作>` 权限码拦截。理由：行级写校验要处理「新建时目标行还不存在」「批量更新跨范围」「移动记录到范围外」等一整套语义，是独立的一次变更；且现有写接口的权限码已覆盖「能不能写」这一层。
2. **不改动前端菜单权限机制**（`router/index.js` 的 `meta.permission`、`appStore.hasPermission`、`Layout.vue` 的菜单派生）。`Layout.vue` 刚修完滚动缺陷，不碰它的菜单逻辑。
3. **不新增独立的「数据权限」顶级菜单。** 范围配置并入角色编辑弹窗（配置对象就是角色，独立菜单会造成「同一个角色的两处配置」）。部门维护页作为「系统管理」分组的一个叶子。
4. **不做跨库递归 CTE、不引入闭包表 / 物化路径。** 见 D4。
5. **不做范围缓存。** 见 D5（每次请求现算），缓存列为后续优化。
6. **不新增第三方依赖**，`deps.yaml` 不变。
7. **不引入业务错误码。** 越权复用既有 403 / 404 口径。

## 需求六项正面回答

### 一、改造范围

**新增（不改既有文件的能力）**

| 层 | 文件 | 内容 |
|---|---|---|
| model | `backend/models/department.go` | `Department`（部门树） |
| model | `backend/models/data_scope.go` | `DataScopeRule`、`DataScopeRuleDepartment`、`DataScope`（已解析结果）、档位常量 |
| model | `backend/models/user.go`（改） | `User.DeptID` + `Dept *Department` 关联 |
| service | `backend/services/department_service.go` | 部门 CRUD、树组装、成环检测、子树展开、删除保护 |
| service | `backend/services/datascope_service.go` | 规则读写、按用户解析范围（并集） |
| service | `backend/services/datascope_scope.go` | `ScopeColumns` + `ApplyDataScope`（唯一构造 SQL 条件的地方） |
| service | `backend/services/user_service.go`（改） | 示范接入：列表/详情接受 `scope` 参数 |
| service | `backend/services/role_service.go`（改） | `DeleteRole` 级联清理该角色的范围规则与部门集合 |
| controller | `backend/controllers/department.go` | 部门维护 4 个 handler |
| controller | `backend/controllers/user.go`（改） | 透传 `scope`、读写 `dept_id` |
| controller | `backend/controllers/role.go`（改） | 角色数据范围读/写 handler |
| middleware | `backend/middleware/datascope.go` | `DataScope(resource)` + `GetDataScope(c)` |
| router | `backend/router/router.go`（改） | 部门 4 条路由、角色范围 2 条路由、`users` 路由挂 `DataScope` |
| database | `backend/database/database.go`（改） | AutoMigrate 3 张新表、4 个新权限码进 `【gen:permissions】` 块 |
| guard | `backend/internal/guard/datascope_wiring_test.go` | 新护栏（见六） |
| frontend | `frontend/src/views/system/dept/index.vue` | 部门维护页 |
| frontend | `frontend/src/api/index.js`（改） | 部门与角色范围 API |
| frontend | `frontend/src/router/index.js`（改） | `system` 分组加 `dept` 叶子 |
| frontend | `frontend/src/views/system/role/index.vue`（改） | 角色弹窗加数据范围配置 |
| frontend | `frontend/src/views/system/user/index.vue`（改） | 用户表单加所属部门、列表加部门列 |
| smoke | `backend/scripts/smoke.sh`（改） | 数据权限断言 |

**不动**

- `backend/_example/**`：黄金范例不注册路由、不进 AutoMigrate，是 `gen-module.sh` 的模板源；改它会撞 `Test_GoldenPathExampleIntact` / `Test_ExampleTemplateMatchesPluralizeRule`。本次**以 `users` 模块作示范接入**。
- `frontend/src/layout/Layout.vue`、`frontend/src/stores/app.js` 的权限派生逻辑。
- `middleware/permission.go`：`PermissionRequired` 与 `AdminRequired` 一行不改。
- 所有既有主规格（`openspec/specs/**`）：本变更是纯 ADDED。
- `deps.yaml`、`eslint-rules/menu-group.js`。

### 二、核心抽象与数据结构

#### 2.1 表：`departments`（多级树）

```go
type Department struct {
	BaseModel
	Name     string `gorm:"size:50;not null" json:"name"`
	ParentID uint   `gorm:"index;not null;default:0" json:"parent_id"` // 0 = 根
	Leader   string `gorm:"size:50" json:"leader"`
	Phone    string `gorm:"size:20" json:"phone"`
	Email    string `gorm:"size:100" json:"email"`
	Sort     int    `gorm:"default:0" json:"sort"`
	Status   int    `gorm:"default:1" json:"status"` // 1启用 0禁用
}
```

- 索引：`parent_id`（树遍历与子树展开的唯一过滤列）。
- 外键：**不建物理外键**（与既有 `user_roles` 等一致，迁移期 SQLite 会关外键），`parent_id` / `dept_id` 的引用完整性由服务层校验。
- 深度：不限制；`0` 仅为「根标记」，**永远不是真实部门 id**（D4 会解释这个约定的安全含义）。

#### 2.2 表：`data_scope_rules`（角色 × 资源 × 档位）

```go
const (
	DataScopeAll          = "all"
	DataScopeDeptAndChild = "dept_and_child"
	DataScopeDept         = "dept"
	DataScopeSelf         = "self"
	DataScopeCustom       = "custom"
	DataScopeResourceAll  = "*" // resource 默认值：作用于该角色接入的全部资源
)

type DataScopeRule struct {
	BaseModel
	RoleID   uint   `gorm:"uniqueIndex:uk_data_scope_role_resource;not null" json:"role_id"`
	Resource string `gorm:"size:50;uniqueIndex:uk_data_scope_role_resource;not null" json:"resource"`
	Scope    string `gorm:"size:20;not null" json:"scope"`
}
```

- 唯一索引 `uk_data_scope_role_resource(role_id, resource)`：一个角色同一资源至多一条规则，写入用 upsert 语义。
- `resource` 本期一律写 `*`；解析时 `resource IN ('*', '<目标资源>')`，同角色两者都在时**资源专属覆盖 `*`**。`resource` 让后续「同一个角色对不同资源给不同范围」不需要改表。

#### 2.3 表：`data_scope_rule_departments`（`custom` 档的部门集合）

```go
type DataScopeRuleDepartment struct {
	RuleID       uint `gorm:"primaryKey" json:"rule_id"`
	DepartmentID uint `gorm:"primaryKey" json:"department_id"`
}
```

- 复合主键 `(rule_id, department_id)`，不内嵌 `BaseModel`（与 `UserRole` 同构）。
- 只在 `scope = 'custom'` 时有行；`custom` **只指向部门集合**（D2 说明为何不含用户集合）。

#### 2.4 已解析结果：`models.DataScope`

```go
// DataScope 是若干「放行来源」的并集：任一来源成立即可见该行。
// 纯数据结构，不含方法（models 层禁止业务方法）。
type DataScope struct {
	All     bool   // true = 不受限（all 档 / is_admin / 无任何规则）
	SelfID  uint   // >0 表示「归属人 = SelfID」这一来源成立
	DeptIDs []uint // 非空表示「归属部门 ∈ DeptIDs」这一来源成立
}
```

`All=false 且 SelfID=0 且 len(DeptIDs)=0` 就是**空集**（不放行任何行）。这个判定**不写成 models 方法**，由 `ApplyDataScope` 在拼接条件时得出。

#### 2.5 `User` 的变更

```go
DeptID uint        `gorm:"index;not null;default:0" json:"dept_id"` // 0 = 未归属任何部门
Dept   *Department `gorm:"foreignKey:DeptID" json:"dept,omitempty"`  // 只读关联，列表 Preload 用
```

`Dept` 是**只读关联**，MUST NOT 在用户写接口里接受嵌套写入（写接口只接受 `dept_id`）。

#### 2.6 `ScopeColumns`（接入方的列映射）

```go
// services/datascope_scope.go
type ScopeColumns struct {
	Owner string // 归属人列，如 "users.id" / "orders.user_id"；留空 = 该资源无归属人维度
	Dept  string // 归属部门列，如 "users.dept_id"；留空 = 该资源无部门维度
}
```

### 三、权限规则配置方式

**配置对象**：角色。一个角色一套范围（本期一套 = 一条 `resource='*'` 规则）。用户多角色时**取并集**（D1）。

**配置入口（前端）**

- 角色管理 → 编辑弹窗 → 新增「数据范围」字段（`el-select` 五档，文案与语义一一对应）：
  - 全部数据 / 本部门及下级数据 / 本部门数据 / 仅本人数据 / 自定义部门数据
- 选中「自定义部门数据」时展开 `el-tree`（`show-checkbox`、`node-key="id"`、`check-strictly`），数据源为 `GET /api/departments/tree`。
- 弹窗打开时用 `GET /api/roles/:id/data-scope` 回显；提交时随角色更新一起 `PUT /api/roles/:id/data-scope`。
- `resource` 字段**不出现在界面上**（本期不做按资源细分）。

**接口**

| 方法与路径 | 权限码 | 请求/响应要点 |
|---|---|---|
| `GET /api/roles/:id/data-scope` | `roles:view` | 返回 `{resource: "*", scope: "dept", dept_ids: [3,5]}`；无规则时 `scope` 返回空串、`dept_ids` 返回 `[]` |
| `PUT /api/roles/:id/data-scope` | `roles:edit` | 请求 `{scope, dept_ids}`；服务端固定写入 `resource="*"`；`scope=custom` 时 `dept_ids` 不得为空 |

**落库语义**

- upsert：`(role_id, '*')` 存在则更新 `scope`，否则插入。
- `custom` 时先删该规则在 `data_scope_rule_departments` 的既有行再插入新集合（全量替换，不是增量）。
- `scope` 不属于五档 → HTTP 200、`code=400`（参数校验失败，沿用既有响应协议）。
- 非 `custom` 档提交的 `dept_ids` MUST 被忽略并清空已存集合（避免切档后残留旧集合在下次切回 custom 时静默生效）。

**角色既有接口的影响**：`PUT /api/roles/:id`（现有）**不**处理范围（保持向后兼容，范围走独立路径）；但 `DELETE /api/roles/:id` MUST 级联清理该角色的 `data_scope_rules` 与其 `data_scope_rule_departments`（否则残留规则会随 id 复用而误生效）。

### 四、业务接入约定

**接入一个资源 = 三处改动，零结构变更。**

**① 路由层**：在该资源所有带 `PermissionRequired("<res>:view")` 的 GET 路由上，把 `DataScope` **紧跟其后**注册：

```go
// backend/router/router.go
userGroup.GET("",   middleware.PermissionRequired("users:view"), middleware.DataScope("users"), controllers.GetUserList)
userGroup.GET("/:id", middleware.PermissionRequired("users:view"), middleware.DataScope("users"), controllers.GetUser)
```

顺序不能颠倒：`PermissionRequired` 先出 403，无权限时不解析范围（省查询，且 403 比空列表语义准确）。

**② 控制器层**：把范围透传给 service（controllers 禁触 gorm，这是唯一的桥）：

```go
// backend/controllers/user.go
func GetUserList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	users, total, err := services.GetUserList(page, pageSize, c.Query("keyword"), middleware.GetDataScope(c))
	...
}
```

**③ 服务层**：在构造 query 的地方套一层（**这是唯一构造 SQL 条件的位置**）：

```go
// backend/services/user_service.go
func GetUserList(page, pageSize int, keyword string, scope *models.DataScope) ([]models.User, int64, error) {
	query := database.DB.Model(&models.User{}).Preload("Roles").Preload("Dept")
	query = ApplyDataScope(query, scope, ScopeColumns{Owner: "users.id", Dept: "users.dept_id"})
	if keyword != "" { query = query.Where("...") } // 其余条件照常叠加
	if err := query.Count(&total).Error; err != nil { return nil, 0, err }
	// 注意：Count 与 Find 必须复用同一个已套范围条件的 query，否则 total 与 list 不一致
}
```

单条详情同理：

```go
func GetUser(id uint, scope *models.DataScope) (*models.User, error) {
	var user models.User
	q := ApplyDataScope(database.DB.Preload("Roles").Preload("Dept"), scope, ScopeColumns{Owner: "users.id", Dept: "users.dept_id"})
	if err := q.First(&user, id).Error; err != nil { return nil, errors.New("用户不存在") } // 范围外与不存在同一条错误
	return &user, nil
}
```

**接入检查清单（新模块照此自查）**

0. **不受限只能是显式的 `&models.DataScope{All: true}`，不能是 `nil`。** `ApplyDataScope` 对 `nil` 的处理是 `1 = 0`（空集）：漏挂中间件、忘传参数必须表现为「列表立刻空掉」这种刺眼的失效，而不是静默拿到全量。这条是整套设计里唯一允许「坏就坏得明显」的地方，不要改成宽松处理。
1. 该资源的表能否定位「归属人」与「归属部门」列？能 → 填 `ScopeColumns`；不能 → 留空，并在代码注释里写明该资源只支持哪几档。
2. 所有 `:view` 的 GET 路由是否都挂了 `DataScope("<res>")`？（漏挂会被 `Test_DataScopeWiringOnReadRoutes` 报红）
3. service 里 `Count` 与 `Find` 是否复用了同一个已套范围的 query？（否则会出现「列表 3 条、total 10 条」这种越权信息泄漏）
4. 单条详情是否把「范围外」与「不存在」合并成同一条错误？（否则可探测）

### 五、与现有权限体系的衔接点

| 衔接点 | 结论 |
|---|---|
| 与 `PermissionRequired` 的先后 | 同一路由链上 `PermissionRequired` **在前**、`DataScope` **在后**。前者是「能不能调这个接口」，后者是「能看哪些行」。两层是 `AND` 关系，不是替代关系。 |
| 与 `AdminRequired` | 无交互。`AdminRequired` 保护的是超管专属接口，与本能力无关。 |
| 与 `is_admin` | `DataScope` 解析阶段先看 `is_admin`，为 true 直接返回 `{All:true}`，**不查角色规则**（省查询，且语义上管理员本就无条件全量）。这与 `PermissionRequired` 对 `isAdmin` 的直通是同一口径。 |
| 与 `user_roles` / `role_permissions` | 只读复用。范围解析按 `user_roles` 取角色，再按其规则取范围；**不改** `role_permissions` 的分配逻辑，「分配权限」弹窗与「数据范围」字段互不影响（前者管功能项，后者管行可见性）。 |
| 与前端菜单权限 | **完全正交**。菜单/路由可见性仍由 `meta.permission` + `hasPermission` 决定，数据范围只影响接口返回的行。故不会出现「菜单看不见但接口能拿到数据」的新洞——接口返回的行仍受范围约束；也不会出现「菜单可见但列表为空且无解释」——列表空态由前端空态提示兜住。 |
| 与响应协议 | 完全复用 `utils/response.go`，不新增码。见 spec 的「越权响应的口径」表。 |
| 与角色删除 | `services.DeleteRole` 增补级联清理 `data_scope_rules` + `data_scope_rule_departments`。 |
| 与用户删除 | `services.DeleteUser` 无需改动（`dept_id` 是用户身上的列，随行删除）。 |
| 与 `initBaseData` | 新增 4 个 `departments:*` 权限码进 `【gen:permissions】` 锚点块；`syncPermissions` 按 code 幂等补齐，存量库自动生效。**不改既有的授权规则**：`user` 角色按既有 `code LIKE '%:view'` 规则会**自动获得** `departments:view`（与其余五个模块的只读演示一致，不为其开特例）；`departments:create/edit/delete` 三个写码不授予 `user` 角色。故普通用户能看到「部门管理」菜单但只能查看，写操作返回 403。**部门树接口本期不接入数据范围**（组织架构通常全员可见，且它本身就是范围解析的输入，接入会形成自指）；该豁免必须在 7.1 的护栏豁免清单里显式列出。 |
| 与 AutoMigrate | 新增 3 个内嵌 `BaseModel` 的模型必须进列表，否则 `Test_AllModelsRegisteredInAutoMigrate` 红。`data_scope_rule_departments` 不内嵌 `BaseModel`，但**仍需**进 AutoMigrate 才会建表（护栏只校验"有 BaseModel 的必须进"，不校验反向缺失，故此处靠任务清单兜住）。 |

### 六、验证要点

**A. 护栏（`make test`，把铁律编译成红灯）**

既有护栏必须继续全绿：`Test_ServiceLayerMustNotImportGin`（范围解析/应用都在 services，禁 gin）、`Test_ControllerLayerMustNotTouchGORM`（controllers 不碰 gorm/database，条件构造只能在 services）、`Test_ControllersMustNotWriteJSONDirectly`、`Test_AllModelsRegisteredInAutoMigrate`、`Test_PermissionCodesRegisteredInBaseData`、`Test_GoldenPathExampleIntact`、`Test_ExampleTemplateMatchesPluralizeRule`、前端两条 RBAC/菜单护栏。

**新增护栏 `Test_DataScopeWiringOnReadRoutes`**（`backend/internal/guard/datascope_wiring_test.go`）：扫描 `router/router.go`，对每一行同时含 `PermissionRequired("<res>:view")` 与 `.GET(` 的路由，断言同一行含 `middleware.DataScope("<res>")`。解析结果为空 → `Fatal`（沿用既有护栏「不许瞎掉」的原则）。护栏只覆盖**已列入豁免清单之外**的资源；豁免清单（如 `dict`、`logs`、`permissions` 等本期明确不接入的只读接口）必须以显式常量列出并附注释，禁止用 `strings.Contains` 之类的模糊匹配静默放过。

**B. 场景可验证性**：`specs/data-scope/spec.md`（28 条）与 `specs/department-hierarchy/spec.md`（11 条）每条 Scenario 都是一个可断言的接口行为——断言点只有三种：HTTP 状态码、响应体 `code`、`data.list` / `data.total` 的集合与计数。无「界面友好」这类不可断言的表述。

**C. 冒烟（`make smoke`，`backend/scripts/smoke.sh`）**：在现有「构建→启动→登录→命中受保护路由」流程后追加数据权限断言段：

1. admin 登录后建部门 A→B→C（三级）、建角色 R（`dept_and_child` 指向 A）、建用户 u1（部门 B）、u2（部门 C）、u3（部门 A）；u2 **绑定 `user` 角色 + R**（`user` 角色提供 `users:view` 操作权，R 提供数据范围——只绑 R 会让 u2 在列表接口先吃 403，断言段失效）。
2. u2 登录 → `GET /api/users` → 断言 `total=3`（A/B/C 各一人，全部命中子树）；再断言响应里不含 `dept_id=0` 的 admin。
3. 把 R 改为 `self` → **同一个 u2 token** 再请求 → 断言 `total=1`（验证「每请求现算」，不需要重登）。
4. u2 请求 `GET /api/users/<u1 的 id>`（同为范围外/范围内切换）→ 断言范围外时 `code=404`。
5. 断言 u2 提交 `POST /api/departments` 返回 `code=403`（`user` 角色按既有 `%:view` 规则只拿到 `departments:view`，没有写码）。
6. 断言 `GET /api/users` 的 `total` 与 `list` 长度在同一响应内自洽（`total >= len(list)`，且收窄后严格小于全表计数）。

**D. 前端**：`npm run build` 通过；`make lint` 通过（`router/index.js` 新增叶子满足 `menu-group.js` 的四个字段要求，且归入 `system` 分组不裸挂顶层）。

**E. 交叉验证点（易错、必测）**

- `total` 是收窄后的计数（复用同一 query）。
- `dept_id = 0` 的用户在 `dept` / `dept_and_child` 下是**空集**，不是「全部无部门用户」，也不是「本人」。
- 子树展开结果集合中**不含 `0`**。
- unknown scope → 空集（fail-closed），不是 `all`。
- `ApplyDataScope` 收到 `nil` scope（路由漏挂中间件 / 忘传参）时是 `1 = 0` 空集，**不是**不受限——漏挂必须表现为「列表立刻空掉」这种刺眼的失效，而不是静默全量。
- 角色删除后无残留规则。

## Decisions（关键决策与备选方案）

### D1 多角色并集：`all` 短路，其余逐档求并集

**结论**：`DataScope` 建模成「放行来源的并集」（`All` / `SelfID` / `DeptIDs` 三个正交字段）。解析时任一角色为 `all` 即整体 `All=true`；其余情况逐档转成来源后并集。

**理由**：「最宽者生效」只有在 `all` 存在时才有形式化含义。`custom(部门3)` 与 `dept(部门5)` 谁更宽没有定义；`self` 与 `dept` 是两个正交维度，`self ⊂ dept` 也不成立（本人可能不在自己部门里，例如借调、虚拟部门）。只取一档会让用户可见范围无理由缩小，属于功能回归。

**被否决的方案**：

- 「档位定宽窄序（all=5, dept_and_child=4, dept=3, self=2, custom=1），多角色取最大值」：`custom` 无法定序（配了部门 3 与配了部门 5 不可比），且会把 `self ∪ dept` 错算成 `dept`（丢失「本人」来源）。
- 「多角色取交集」：与「并集」相反，会让持有多个受限角色的用户几乎看不到数据，属实质降权。

### D2 `custom` 只指向部门集合，不指向用户集合

**结论**：`custom` = 一组部门（精确匹配，不含下级）。`data_scope_rule_departments` 只存 `department_id`。

**理由**：

1. 部门是稳定的组织维度，"某些部门的人"已覆盖绝大多数行级隔离诉求（如「华东区能看华东」）。
2. 指定用户集合在人员调岗后即失效，需要持续人工维护，且与「用户归属部门」形成两套并行真相。
3. 若将来确需，加一张 `data_scope_rule_users(rule_id, user_id)` 并在 `DataScope` 增加一个 `UserIDs` 来源即可，**不改现有表结构**，也不破坏本期的解析逻辑。

**被否决的方案**：「custom = 部门集合 + 用户集合，两者都要」——本期无明确业务需求，多一个维度就多一组场景与一组测试，属超配（档位 L 已由跨端与安全不可逆性占满）。

### D3 范围注入：middleware 解析 → context → controller 透传 → service 组合条件

**结论**：三层分工固定为——中间件解析并写 context；控制器读出并透传；服务层用 `ApplyDataScope` 组合 GORM 条件。

**理由**（这是被护栏逼出来的唯一合法解，不是口味问题）：

- `services/` **禁止 import gin**（`Test_ServiceLayerMustNotImportGin`）→ 服务层无法自己读 `gin.Context`，必须由控制器把范围当**普通值**传进去。
- `controllers/` **禁止 import gorm 与 `database`**（`Test_ControllerLayerMustNotTouchGORM`）→ 条件构造不能写在控制器。
- 因此「读 DB 解析」只能在 services（middleware 通过 services 调用），「拼条件」也只能在 services，「桥」只能是 controller 的一个参数。三者缺一不可。

**被否决的方案**：

- 「middleware 把 `*gorm.DB` 条件句柄塞进 context」：会把 SQL 语义泄漏到 HTTP 层，且控制器虽不 import gorm 却要传递 gorm 句柄，实质绕开护栏意图。
- 「service 自己读 gin context」（如把 `*gin.Context` 放 `context.Context` 里传递）：形式上绕过了 import 检查，但违反分层铁律的实质，护栏精神上不允许。
- 「controller 传 `userID`，service 自己解析范围」：也可行（services 能读 DB），且看起来更省中间件；**否决理由**是「是否接入了数据权限」变得不可见——路由上看不出、护栏无法静态检查、AI 生成新模块时极易整体漏掉。选中间件是为了让「接入」这件事**可见且可被静态验证**。

### D4 子树展开：一次全表两列 + 内存 BFS，禁递归 CTE

**结论**：`SELECT id, parent_id FROM departments` 一次取全表两列，Go 里建 `map[parentID][]childID`，BFS 收集子树 id，带 `visited` 防环。

**理由**：

1. 项目同时支持 SQLite（`glebarez/sqlite`）与 MySQL。`WITH RECURSIVE` 在 MySQL 8+ 才有、在 SQLite 需 ≥3.8.3，两库的递归深度上限与写法不一致，GORM 也无统一抽象 → 一旦引入就要分方言分支，成为长期漂移源。
2. 基线规模下部门是百级/千级，两列全表查询的成本远低于任何递归 SQL 的复杂度。
3. 内存 BFS 天然可加 `visited`，脏数据成环时终止而非挂死——递归 CTE 遇到环会直接报错或无限递归。

**被否决的方案**：

- 「闭包表 / 物化路径 `path` 字段」：读快，但每次移动部门都要重算子树路径，写路径复杂度高、易腐化；本期读多写极少，不划算。
- 「按方言分支发 raw recursive CTE」：见上。

**安全细节（必读）**：`0` 只是「根」的标记。展开时 MUST 从**用户自己的 `dept_id`** 出发，且 `dept_id = 0` 时**直接空集**；`0` MUST NOT 进入结果集合。否则 `dept_id IN (..., 0)` 会把**全部无部门用户**放行——这是本变更最容易造成的越权。

### D5 范围每请求现算，不入 JWT、不做缓存

**结论**：解析发生在每次受保护请求；`DataScope` 不进 token claim，不写入任何登录期快照。

**理由**：把范围固化成登录期快照，就意味着「改规则/调部门后必须重新登录才生效」——这是数据权限最常被投诉的体验问题，且对管理员而言是**权限回收不生效**的安全问题（卸掉一个人的部门，他还能看到旧范围直到 token 过期）。现算的代价是每请求 1~2 次轻量查询，在基线规模下可接受。

**被否决的方案**：「登录时算好写进 JWT」——token 体积膨胀 + 范围变更延迟生效 + 需要 token 吊销机制（本期没有）。「进程内缓存 + 失效通知」——需要跨实例失效机制，本期没有多实例部署诉求，列为后续优化。

### D6 无部门归属（`dept_id = 0`）在 dept 两档下为**空集**

**结论**：`dept` / `dept_and_child` 档对 `dept_id = 0` 的用户不产生任何放行来源 → 空集。MUST NOT 退化成本人，MUST NOT 匹配 `dept_id = 0` 的行。

**理由**：

- 档位语义是「按部门」。不属于任何部门 → 按部门语义无任何行满足，空集是语义自洽的唯一答案。
- 退化成本人会引入**权限扩大**：管理员把某人从部门移出（通常是离职/待定岗）的本意是收紧，结果该角色反而开始放行"本人"记录，是不可预期的行为变化。
- 匹配 `dept_id = 0` 是所有无部门用户互相可见，是明确的越权。

**兜住可用性**：需要「自己看自己」的场景应配 `self` 档（或额外挂一个 `self` 档角色，并集天然生效）。这条 MUST 写进前端档位说明文案，避免管理员误配后只见空列表。

### D7 越权响应沿用 403 / 404 双口径，单条不暴露存在性

**结论**：缺操作权 → HTTP 403 / `code=403`；单条落在范围外 → HTTP 200 / `code=404`（与「不存在」一字不差）；列表收窄（含收窄为空）→ HTTP 200 / `code=200`。

**理由**：若单条用 403 表达「越权」，攻击者可用状态码差异**枚举范围外记录是否存在**（403 = 存在但你不能看，404 = 不存在）。用相同的 404 消除这个侧信道，同时不需要新增业务码，与 `backend/CLAUDE.md` 的响应协议表完全一致。

**被否决的方案**：「新增 `40301 数据范围不足` 业务码」——会引入协议新档，前端要处理新分支，且暴露存在性。

### D8 示例绝不改 `_example/`，示范接入选 `users`

**结论**：接入示范落在 `services/user_service.go` + `controllers/user.go` + `router.go` 的 users 段。

**理由**：`_example/` 不注册路由、不进 AutoMigrate，是 `gen-module.sh` 的模板源；接它证明不了「真实可用」，且改动会撞 `Test_GoldenPathExampleIntact` 与 `Test_ExampleTemplateMatchesPluralizeRule` 两个模板契约测试。`users` 是全基座唯一「有真实路由 + 有真实表 + 有真实归属维度」的模块。

### D9 角色 `status` 不参与范围解析（与既有 RBAC 保持一致）

**结论**：解析时按 `user_roles` 取全部角色，不过滤 `role.Status`。

**理由**：既有 `PermissionRequired` 也不看 `role.Status`（它只查 `role_permissions`）。若范围解析单独过滤状态，会出现「权限码仍生效但数据范围被收回」的错配，比现状更难排查。角色禁用语义属于既有 RBAC 的既有缺口，不在本变更范围内扩张。

## Risks / Trade-offs

| 风险 | 影响 | 缓解 |
|---|---|---|
| **配错即越权**（把档位配成 `all`，或漏挂中间件导致静默全量） | 高：数据外泄且不可逆 | ①新增 `Test_DataScopeWiringOnReadRoutes` 护栏，漏挂即 `make test` 红；②`ApplyDataScope` 在 `scope == nil` 或两维列都留空且非 `all` 时返回 `1 = 0`（fail-closed）；③smoke 断言非管理员 u2 的 `total` 严格小于全表计数——这是「范围真的生效」的唯一端到端证据；④范围解析失败返回 500 而非降级为全量 |
| `Count` 与 `Find` 未复用同一 query → `total` 泄漏全表计数 | 中：泄漏「总量」这一元信息 | 接入清单第 3 条 + smoke 断言 `total` 与 `list` 自洽 |
| `dept_id = 0` 被当成普通部门 id 参与 `IN` | 高：全部无部门用户互相可见 | D4/D6 显式约定 + spec 两条专门 Scenario + smoke 断言响应不含 `dept_id=0` 的 admin |
| 部门树成环（脏数据或并发写） | 中：BFS 挂死导致请求超时 | 服务层成环检测（写时拒绝）+ BFS `visited`（读时兜住）；hierarchy spec 有专门 Scenario |
| 每请求多 1~2 次查询 | 低：基线规模可忽略 | 明确列为非目标（不做缓存）；若将来成为瓶颈，加进程内 TTL 缓存 + 失效钩子，不改抽象 |
| 部门表全量加载 | 低：百级/千级 | 同上；如超万级再考虑按子树懒加载 |
| 角色删除残留规则（角色 id 复用后误生效） | 中：新角色莫名继承旧范围 | `DeleteRole` 级联清理 + tasks 里有明确任务 |
| 未接入的资源行为不变，但用户误以为「数据权限已全覆盖」 | 中：认知风险 | 护栏的豁免清单必须以显式常量列出并附注释；proposal 的 Non-Goals 与 design 上表明确「选点接入，不是全量改造」 |
| 前端档位文案与语义不一致（如把 `dept` 说成"本部门及下级"） | 中：管理员按错理解配置 | 档位文案在 design 三节给定，tasks 要求文案与 spec 语义表逐条对照 |
| `users` 列表 `Preload("Dept")` 增加一次查询 | 低 | 可接受；`Dept` 为只读关联 |

## 开放问题

1. **【推断，待确认】示范接入选 `users` 而非 `_example`**：`users` 是全基座唯一有真实路由与真实归属维度的模块；`_example` 是模板源，改它会撞两个模板契约测试。若主理人希望示范落在别处（如新建一个业务模块），需重新评估任务清单。
2. **【推断，待确认】前端形态**：只加「角色数据范围配置（并入角色编辑弹窗）」+ 部门维护页；**不新增**独立的「数据权限」顶级菜单。仍有 `users` 表单/列表的部门字段改动（否则 `dept` 档无法配置，闭环断裂）。
3. **【推断，待确认】越权响应口径**：沿用既有 403 / 404，不新增业务错误码（D7 已给出理由）。
4. **【推断，待确认】部门 `status = 0` 的语义**：本设计取「禁用只表示不可在界面上选用新归属，不改既有归属行的可见性，子树展开也照常穿透」。若业务希望「禁用部门的下级整体不可见」，需改动 D4 的展开规则与一条新增 Scenario——属业务口径，须主理人确认后再实现。
5. **`users` 之外还有哪些资源本期要接入**：本设计按「只接 `users` 作示范」编写，护栏的豁免清单据此列出其余资源。若主理人要求本期多接资源，任务清单需增加对应的三处改动（每个资源约 +1 任务）。
6. **批量数据修正**：把存量用户的 `dept_id` 一次性导入（如从 HR 系统）不在本期范围，未提供导入接口。
