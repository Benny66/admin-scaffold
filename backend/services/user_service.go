package services

import (
	"base-backend/database"
	"base-backend/models"
	"base-backend/utils"
	"errors"
)

// GetUserList 分页查询用户列表。
//
// scope 是该请求的行级可见范围，由控制器从 middleware.GetDataScope(c) 透传进来
// （services 层禁止 import gin，故范围只能以普通值传入）。scope 为 nil 时
// ApplyDataScope 会翻译成 `1 = 0`（空集，fail-closed）——漏挂中间件或忘传参的表现
// 必须是「列表立刻空掉」，不能是静默全量。
func GetUserList(page, pageSize int, keyword string, scope *models.DataScope) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	query := database.DB.Model(&models.User{}).Preload("Roles").Preload("Dept")
	// 立刻套范围，后续 keyword 等条件照常叠加到同一个 query 上。
	query = ApplyDataScope(query, scope, ScopeColumns{Owner: "users.id", Dept: "users.dept_id"})
	if keyword != "" {
		query = query.Where("username LIKE ? OR real_name LIKE ? OR phone LIKE ?",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}

	// Count 与 Find MUST 复用同一个已套范围的 query。
	// 在这里另起一个 database.DB.Model(...) 会让 total 绕过范围，泄漏「全表有多少行」
	// 这一元信息，出现「列表 3 条、total 10 条」的越权假象。
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&users).Error; err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// GetUser 获取单个用户（受数据范围约束）。
//
// 范围外与不存在统一返回「用户不存在」：若两者用不同状态码或文案，可以用响应差异
// 枚举出「这条记录存在但你看不到」，等于把单条接口变成存在性探测器（design D7）。
func GetUser(id uint, scope *models.DataScope) (*models.User, error) {
	var user models.User

	query := database.DB.Preload("Roles").Preload("Dept")
	query = ApplyDataScope(query, scope, ScopeColumns{Owner: "users.id", Dept: "users.dept_id"})
	if err := query.First(&user, id).Error; err != nil {
		return nil, errors.New("用户不存在")
	}
	return &user, nil
}

// CreateUser 创建用户。
//
// deptID = 0 表示「未归属任何部门」，放行不做校验（0 是「无归属」标记，不是真实部门 id）；
// deptID > 0 时要求部门存在且启用，否则返回可读错误（控制器转 400）。
func CreateUser(user *models.User, roleIDs []uint, deptID uint) error {
	// 检查用户名唯一
	var count int64
	database.DB.Model(&models.User{}).Where("username = ?", user.Username).Count(&count)
	if count > 0 {
		return errors.New("用户名已存在")
	}

	if deptID > 0 {
		if err := assertDepartmentAssignable(deptID); err != nil {
			return err
		}
	}
	user.DeptID = deptID

	// 密码加密
	if user.Password == "" {
		user.Password = "123456"
	}
	hash, err := utils.HashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hash

	if err := database.DB.Create(user).Error; err != nil {
		return err
	}

	// 绑定角色
	if len(roleIDs) > 0 {
		for _, roleID := range roleIDs {
			database.DB.Create(&models.UserRole{UserID: user.ID, RoleID: roleID})
		}
	}
	return nil
}

// UpdateUser 更新用户（不含密码）。
//
// deptID 用指针区分「未传」与「传 0」：未传 = 不动所属部门；传 0 = 清空归属（放行，
// 不校验）；传 >0 = 校验部门存在且启用后再写。若用值类型，0 会被当成「没传」，
// 管理员就永远无法把用户移出部门。
func UpdateUser(id uint, updates map[string]interface{}, roleIDs []uint, deptID *uint) error {
	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		return errors.New("用户不存在")
	}

	if deptID != nil {
		if *deptID > 0 {
			if err := assertDepartmentAssignable(*deptID); err != nil {
				return err
			}
		}
		updates["dept_id"] = *deptID
	}

	if err := database.DB.Model(&user).Updates(updates).Error; err != nil {
		return err
	}

	// 更新角色（先删后增）
	if roleIDs != nil {
		database.DB.Where("user_id = ?", id).Delete(&models.UserRole{})
		for _, roleID := range roleIDs {
			database.DB.Create(&models.UserRole{UserID: id, RoleID: roleID})
		}
	}
	return nil
}

// assertDepartmentAssignable 校验部门可作为「归属」：必须存在且启用（status = 1）。
// 禁用部门仍可保留既有归属行（见 design 开放问题 4），但不允许新指派或改派进去。
func assertDepartmentAssignable(deptID uint) error {
	var count int64
	if err := database.DB.Model(&models.Department{}).
		Where("id = ? AND status = ?", deptID, 1).
		Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return errors.New("所属部门不存在或已禁用")
	}
	return nil
}

// DeleteUser 删除用户
func DeleteUser(id uint) error {
	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		return errors.New("用户不存在")
	}
	if user.IsAdmin {
		return errors.New("不能删除超级管理员")
	}

	database.DB.Where("user_id = ?", id).Delete(&models.UserRole{})
	return database.DB.Delete(&user).Error
}

// ResetPassword 重置密码
func ResetPassword(id uint, newPassword string) error {
	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		return errors.New("用户不存在")
	}

	hash, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}
	return database.DB.Model(&user).Update("password", hash).Error
}

// ToggleUserStatus 启用/禁用用户
func ToggleUserStatus(id uint, status int) error {
	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		return errors.New("用户不存在")
	}
	if user.IsAdmin && status == 0 {
		return errors.New("不能禁用超级管理员")
	}
	return database.DB.Model(&user).Update("status", status).Error
}
