package models

// 数据范围档位常量。
//
// 取值是规则表与解析逻辑之间的契约，前端下拉框的 value 也直接使用这些字符串，
// 变更会同时破坏存量数据与界面回显（guard 的 Test_DataScopeConstantsMatchSpec 会报红）。
const (
	DataScopeAll          = "all"            // 全部数据：不受任何行级限制
	DataScopeDeptAndChild = "dept_and_child" // 本部门及下级数据
	DataScopeDept         = "dept"           // 本部门数据
	DataScopeSelf         = "self"           // 仅本人数据
	DataScopeCustom       = "custom"         // 自定义部门数据（精确匹配，不展开下级）

	// DataScopeResourceAll 是 resource 列的默认值：作用于该角色接入的全部资源。
	// 解析时按 resource IN ('*', '<目标资源>') 取规则，同角色两者都在则资源专属覆盖 '*'。
	DataScopeResourceAll = "*"
)

// DataScopeRule 角色 × 资源 × 档位规则。
//
// uk_data_scope_role_resource(role_id, resource)：一个角色同一资源至多一条规则，
// 故写入用 upsert 语义（存在则更新 scope）。索引名是迁移核对点，不要改名。
type DataScopeRule struct {
	BaseModel
	RoleID   uint   `gorm:"uniqueIndex:uk_data_scope_role_resource;not null" json:"role_id"`
	Resource string `gorm:"size:50;uniqueIndex:uk_data_scope_role_resource;not null" json:"resource"`
	Scope    string `gorm:"size:20;not null" json:"scope"`
}

// DataScopeRuleDepartment custom 档的部门集合（仅 scope = 'custom' 时有行）。
//
// 复合主键 (rule_id, department_id)，不内嵌 BaseModel——与 UserRole 同构。
// 代价是 AutoMigrate 的模型完整性护栏（只校验「内嵌 BaseModel 的必须进迁移列表」）
// 不会替你发现漏注册，注册由人工保证。
type DataScopeRuleDepartment struct {
	RuleID       uint `gorm:"primaryKey" json:"rule_id"`
	DepartmentID uint `gorm:"primaryKey" json:"department_id"`
}

// DataScope 是若干「放行来源」的并集：任一来源成立即可见该行。
//
// 纯数据结构，不含任何方法（models 层禁止业务方法）。因此
// All=false 且 SelfID=0 且 len(DeptIDs)=0 这种「空集」不靠方法判定，
// 由 services.ApplyDataScope 在拼接条件时得出（无可用来源 → 1 = 0，fail-closed）。
type DataScope struct {
	All     bool   // true = 不受限（all 档 / is_admin / 无任何规则）
	SelfID  uint   // >0 表示「归属人 = SelfID」这一来源成立
	DeptIDs []uint // 非空表示「归属部门 ∈ DeptIDs」这一来源成立
}
