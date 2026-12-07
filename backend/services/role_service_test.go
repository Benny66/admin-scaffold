package services

import (
	"base-backend/database"
	"base-backend/models"
	"strings"
	"testing"
)

// Test_DeleteRoleCascadeDataScope 覆盖 3.4：删除角色后规则与部门集合均无残留，
// 且既有 UserRole / RolePermission 清理行为不变、其它角色的规则不受影响。
func Test_DeleteRoleCascadeDataScope(t *testing.T) {
	setupTestDB(t)

	role := mustCreateRole(t, "cascade-role")
	other := mustCreateRole(t, "keep-role")
	d1 := mustCreateDept(t, "D1", 0)
	d2 := mustCreateDept(t, "D2", 0)

	if err := SetRoleDataScope(role.ID, models.DataScopeCustom, []uint{d1.ID, d2.ID}); err != nil {
		t.Fatalf("写入被删角色的规则失败: %v", err)
	}
	if err := SetRoleDataScope(other.ID, models.DataScopeCustom, []uint{d1.ID}); err != nil {
		t.Fatalf("写入保留角色的规则失败: %v", err)
	}

	// 造齐四类关联：user_roles、role_permissions、data_scope_rules、data_scope_rule_departments。
	user := mustCreateUser(t, "cascade-user", 0)
	bindUserRole(t, user.ID, role.ID)
	perm := models.Permission{Name: "查看用户", Code: "users:view", Type: "api", Status: 1}
	if err := database.DB.Create(&perm).Error; err != nil {
		t.Fatalf("创建权限失败: %v", err)
	}
	if err := database.DB.Create(&models.RolePermission{RoleID: role.ID, PermissionID: perm.ID}).Error; err != nil {
		t.Fatalf("创建角色权限关联失败: %v", err)
	}

	if err := DeleteRole(role.ID); err != nil {
		t.Fatalf("删除角色失败: %v", err)
	}

	assertCount(t, "被删角色的规则", &models.DataScopeRule{}, "role_id = ?", role.ID, 0)
	assertCount(t, "被删角色的用户关联", &models.UserRole{}, "role_id = ?", role.ID, 0)
	assertCount(t, "被删角色的权限关联", &models.RolePermission{}, "role_id = ?", role.ID, 0)

	// 子表残留检查：被删角色的 rule 已不存在，其部门集合也不能有人响应。
	var orphanDeptRows int64
	database.DB.Model(&models.DataScopeRuleDepartment{}).
		Where("rule_id NOT IN (?)", database.DB.Model(&models.DataScopeRule{}).Select("id")).
		Count(&orphanDeptRows)
	if orphanDeptRows != 0 {
		t.Fatalf("data_scope_rule_departments 残留 %d 行孤儿数据（先删父表会丢 rule id）", orphanDeptRows)
	}

	// 其它角色的规则与集合必须原样保留。
	assertCount(t, "保留角色的规则", &models.DataScopeRule{}, "role_id = ?", other.ID, 1)
	dto, err := GetRoleDataScope(other.ID)
	if err != nil {
		t.Fatalf("读取保留角色的范围失败: %v", err)
	}
	assertSameIDSet(t, "保留角色的部门集合", dto.DeptIDs, []uint{d1.ID})
}

// Test_DeleteRoleGuardsUnchanged 覆盖：既有返回值语义与超级管理员保护不被改动。
func Test_DeleteRoleGuardsUnchanged(t *testing.T) {
	setupTestDB(t)

	admin := mustCreateRole(t, "admin")
	if err := DeleteRole(admin.ID); err == nil || !strings.Contains(err.Error(), "不能删除超级管理员角色") {
		t.Fatalf("admin 角色必须不可删，实际 err=%v", err)
	}
	assertCount(t, "admin 角色仍存在", &models.Role{}, "id = ?", admin.ID, 1)

	if err := DeleteRole(999999); err == nil || !strings.Contains(err.Error(), "角色不存在") {
		t.Fatalf("不存在的角色应返回「角色不存在」，实际 err=%v", err)
	}
}

// assertCount 断言某表在给定条件下的行数。
func assertCount(t *testing.T, what string, model interface{}, where string, arg interface{}, want int64) {
	t.Helper()
	var got int64
	if err := database.DB.Model(model).Where(where, arg).Count(&got).Error; err != nil {
		t.Fatalf("%s: 计数失败: %v", what, err)
	}
	if got != want {
		t.Fatalf("%s: 期望 %d 行，实际 %d 行", what, want, got)
	}
}
