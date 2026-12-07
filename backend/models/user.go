package models

// User 用户模型
type User struct {
	BaseModel
	Username string `gorm:"uniqueIndex;size:50;not null" json:"username"`
	Password string `gorm:"size:255;not null" json:"-"`
	RealName string `gorm:"size:50" json:"real_name"`
	Email    string `gorm:"size:100" json:"email"`
	Phone    string `gorm:"size:20" json:"phone"`
	Avatar   string `gorm:"size:255" json:"avatar"`
	Status   int    `gorm:"default:1" json:"status"` // 1:启用 0:禁用
	IsAdmin  bool   `gorm:"default:false" json:"is_admin"`
	// OpenID 微信小程序 openid（可空，仅 mp-login 创建的用户有值；不外泄到 API 响应）。
	// `default:null` 是必须的：Go 零值落库是空串，而唯一索引把空串当普通值，于是第二个
	// 不带 openid 的用户（后台建号的常态）就会撞 `UNIQUE constraint failed: users.open_id`，
	// 表现是「创建用户接口不可用」。带 default 后 GORM 跳过零值字段、落 NULL，
	// 而 SQLite 与 MySQL 的唯一索引都允许多个 NULL——语义正好是「可空的唯一值」。
	OpenID string `gorm:"uniqueIndex;size:64;default:null" json:"-"`
	Roles  []Role `gorm:"many2many:user_roles;" json:"roles,omitempty"`
	// DeptID 所属部门 id。dept_id = 0 表示未归属任何部门（不是「根部门」）：
	// dept / dept_and_child 两档对未归属部门的用户一律解析为空集，不退化成本人。
	DeptID uint `gorm:"index;not null;default:0" json:"dept_id"`
	// Dept 只读关联，供列表 Preload 展示部门名；写接口只接受 dept_id，
	// 不在此处接受嵌套写入（见 design 二·2.5）。
	// `-:migration` 是必须的：默认 GORM 会为 belongs-to 建物理外键
	// fk_users_dept(dept_id → departments.id)，而 dept_id = 0（未归属）不满足该约束，
	// 启用 PRAGMA foreign_keys 后插入会失败。design 明确「不建物理外键，引用完整性由
	// 服务层校验」，故迁移期跳过该关联，Preload 不受影响。
	Dept        *Department `gorm:"foreignKey:DeptID;-:migration" json:"dept,omitempty"`
	LastLoginAt string      `gorm:"size:30" json:"last_login_at"`
	LastLoginIP string      `gorm:"size:50" json:"last_login_ip"`
	Remark      string      `gorm:"size:500" json:"remark"`
}

// Role 角色模型
type Role struct {
	BaseModel
	Name        string `gorm:"uniqueIndex;size:50;not null" json:"name"`
	Code        string `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Description string `gorm:"size:255" json:"description"`
	Status      int    `gorm:"default:1" json:"status"` // 1:启用 0:禁用
	Sort        int    `gorm:"default:0" json:"sort"`
	Users       []User `gorm:"many2many:user_roles;" json:"users,omitempty"`
}

// UserRole 用户角色关联表
type UserRole struct {
	UserID uint `gorm:"primaryKey" json:"user_id"`
	RoleID uint `gorm:"primaryKey" json:"role_id"`
}

// Permission 权限模型
type Permission struct {
	BaseModel
	Name     string `gorm:"size:100;not null" json:"name"`
	Code     string `gorm:"uniqueIndex;size:100;not null" json:"code"`
	Type     string `gorm:"size:20" json:"type"` // menu:菜单 button:按钮 api:接口
	ParentID uint   `json:"parent_id"`
	Path     string `gorm:"size:255" json:"path"`
	Icon     string `gorm:"size:100" json:"icon"`
	Sort     int    `gorm:"default:0" json:"sort"`
	Status   int    `gorm:"default:1" json:"status"`
}

// RolePermission 角色权限关联表
type RolePermission struct {
	RoleID       uint `gorm:"primaryKey" json:"role_id"`
	PermissionID uint `gorm:"primaryKey" json:"permission_id"`
}
