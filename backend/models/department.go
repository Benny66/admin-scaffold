package models

// Department 部门模型（多级树）
//
// 树形结构用 parent_id 单列表达：parent_id = 0 是「根」标记，不是真实部门 id。
// 该约定有安全含义——子树展开必须从用户自己的 dept_id 出发，且 dept_id = 0 时直接
// 返回空集，0 永远不得进入任何 dept_id IN (...) 的条件集合，否则会把全部无部门用户
// 放行（见 design D4 / D6）。
//
// 层级深度不做限制；不建物理外键（与 user_roles 等既有关系表一致），parent_id 的
// 引用完整性由服务层校验（含成环检测）。
type Department struct {
	BaseModel
	Name     string `gorm:"size:50;not null" json:"name"`
	ParentID uint   `gorm:"index;not null;default:0" json:"parent_id"` // 0 = 根标记，不是真实部门 id
	Leader   string `gorm:"size:50" json:"leader"`
	Phone    string `gorm:"size:20" json:"phone"`
	Email    string `gorm:"size:100" json:"email"`
	Sort     int    `gorm:"default:0" json:"sort"`
	Status   int    `gorm:"default:1" json:"status"` // 1:启用 0:禁用
}
