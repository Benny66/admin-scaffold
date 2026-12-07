# 变更状态

mode: standard
档位: L（暂定，待探路澄清后由主理人确认）
形态: 后端基座能力 + 前端配置界面（跨端）
技术栈: Go 1.25 + Gin + GORM（backend/）｜Vue 3.4 + Element Plus（frontend/）｜SQLite 默认 / MySQL
验收方式: make test（含 internal/guard 护栏）+ make lint + make smoke + 前端 npm run build + 数据权限场景的接口级实测

## 定档理由（初判）

L 级：涉及数据库结构变更（新增数据范围规则表，可能新增部门表）、鉴权链路改造（middleware）、
跨端（后端能力 + 前端配置 UI）、且存在「规则配置错 = 越权读写」的安全不可逆风险。

## 已定口径（用户在澄清阶段明确拍板）

1. **组织架构**：本次引入最小部门模型（Dept 树表 + User.dept_id），且部门管理 MUST 支持**多级树形结构**（非单层）。
2. **规则挂载**：数据范围规则挂在 **Role**（一角色一套范围，用户多角色取并集/最宽者生效）；规则表保留 resource 维度但本期 UI 不暴露。
3. **读写边界**：本次只做**读隔离**（列表 + 单条详情）；写/删越权仍由现有 `<资源>:<动作>` 权限码拦截。
4. **兼容基线**：未配置规则的普通用户默认全量放行（等于现状）+ `is_admin` 无条件全量——由「保留并兼容当前菜单权限控制」推出。

## 推断口径（待用户确认，不改变规格骨架）

- 示范接入选 `users` 模块（列表 + 详情），不选 `_example`（它不注册路由、不进 AutoMigrate，是模板源）
- 前端只加「角色数据范围配置」（并入角色编辑弹窗）+ 部门维护页，不新增独立数据权限菜单
- 越权访问沿用既有响应口径（403 / 单条 404），不新增业务错误码

## 范围外必要修复（不计入 24 条任务）

1. **`models/user.go` 的 `Dept` 关联加 `-:migration`**（批 2 发现）：GORM 默认会为 `Dept *Department`
   自动建物理外键 `fk_users_dept`，违反 design「不建物理外键」的约定；且启用 `PRAGMA foreign_keys`
   后 `dept_id = 0` 插入 admin 失败、被 `initBaseData` 吞错，导致**新库没有 admin、登录不可用**。
   → 已修复；批 1~修复之间初始化过的开发库需删库重建（AutoMigrate 不会删既有约束）。

2. **`models/user.go` 的 `OpenID` 加 `default:null`**（批 5 发现，阻塞 7.2 冒烟）：
   既有 `uniqueIndex` + Go 零值落空串，使**通过 API 创建第二个用户即 400**
   （`UNIQUE constraint failed: users.open_id`）。带 `default:null` 后 GORM 跳过零值写入、落 NULL，
   SQLite/MySQL 的唯一索引均允许多个 NULL。属既有缺陷，与本需求无关，但为让 7.2 可验证必须修。

3. **`controllers/auth.go` 的 `GetUserInfo` 显式传 `&models.DataScope{All: true}`**（批 5 连带）：
   `GetUser` 加了 scope 参数后，此处是「本人读自己的信息」语义，传 `nil` 会因 fail-closed
   让所有非管理员读不到自己。

更新: 2026-12-07
