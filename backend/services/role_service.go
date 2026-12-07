package services

import (
	"base-backend/database"
	"base-backend/models"
	"errors"
)

// GetRoleList 分页查询角色列表
func GetRoleList(page, pageSize int, keyword string) ([]models.Role, int64, error) {
	var roles []models.Role
	var total int64

	query := database.DB.Model(&models.Role{})
	if keyword != "" {
		query = query.Where("name LIKE ? OR code LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("sort ASC, id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&roles).Error; err != nil {
		return nil, 0, err
	}
	return roles, total, nil
}

// GetAllRoles 获取所有角色
func GetAllRoles() ([]models.Role, error) {
	var roles []models.Role
	if err := database.DB.Order("sort ASC, id ASC").Find(&roles).Error; err != nil {
		return nil, err
	}
	return roles, nil
}

// GetRole 获取单个角色
func GetRole(id uint) (*models.Role, error) {
	var role models.Role
	if err := database.DB.First(&role, id).Error; err != nil {
		return nil, errors.New("角色不存在")
	}
	return &role, nil
}

// CreateRole 创建角色
func CreateRole(role *models.Role) error {
	var count int64
	database.DB.Model(&models.Role{}).Where("code = ?", role.Code).Count(&count)
	if count > 0 {
		return errors.New("角色编码已存在")
	}
	return database.DB.Create(role).Error
}

// UpdateRole 更新角色
func UpdateRole(id uint, updates map[string]interface{}) error {
	var role models.Role
	if err := database.DB.First(&role, id).Error; err != nil {
		return errors.New("角色不存在")
	}
	return database.DB.Model(&role).Updates(updates).Error
}

// DeleteRole 删除角色
func DeleteRole(id uint) error {
	var role models.Role
	if err := database.DB.First(&role, id).Error; err != nil {
		return errors.New("角色不存在")
	}
	if role.Code == "admin" {
		return errors.New("不能删除超级管理员角色")
	}

	database.DB.Where("role_id = ?", id).Delete(&models.UserRole{})
	database.DB.Where("role_id = ?", id).Delete(&models.RolePermission{})

	// 级联清理该角色的数据范围规则与其部门集合。
	// 顺序必须是「先子表 data_scope_rule_departments、后父表 data_scope_rules」：
	// 先删父表就丢了 rule id，子表行将永久残留；而残留规则会随角色 id 复用误生效
	// （新角色莫名继承旧范围），属静默越权。
	var ruleIDs []uint
	database.DB.Model(&models.DataScopeRule{}).Where("role_id = ?", id).Pluck("id", &ruleIDs)
	if len(ruleIDs) > 0 {
		database.DB.Where("rule_id IN ?", ruleIDs).Delete(&models.DataScopeRuleDepartment{})
	}
	database.DB.Where("role_id = ?", id).Delete(&models.DataScopeRule{})

	return database.DB.Delete(&role).Error
}
