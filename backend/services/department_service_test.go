package services

import (
	"base-backend/database"
	"base-backend/models"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// setupTestDB 用 t.TempDir() 下的临时 SQLite 替换全局 database.DB，测试结束后复原。
//
// 与生产保持同一驱动（glebarez/sqlite）与同一 AutoMigrate 清单，故 SQL 行为（含
// NOT NULL / 唯一索引）与真实库一致；不引入新依赖。
func setupTestDB(t *testing.T) {
	t.Helper()

	dsn := filepath.Join(t.TempDir(), "test.db")
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开临时 SQLite 失败: %v", err)
	}
	err = db.AutoMigrate(
		&models.Department{},
		&models.DataScopeRule{},
		&models.DataScopeRuleDepartment{},
		&models.Role{},
		&models.User{},
		&models.UserRole{},
		&models.Permission{},
		&models.RolePermission{},
	)
	if err != nil {
		t.Fatalf("迁移临时库失败: %v", err)
	}

	original := database.DB
	database.DB = db
	t.Cleanup(func() {
		database.DB = original
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
}

// mustCreateDept 建部门并返回含自增 id 的记录。
func mustCreateDept(t *testing.T, name string, parentID uint) models.Department {
	t.Helper()
	dept := models.Department{Name: name, ParentID: parentID, Status: 1}
	if err := CreateDepartment(&dept); err != nil {
		t.Fatalf("创建部门 %s 失败: %v", name, err)
	}
	return dept
}

// mustCreateRole 建角色并返回含自增 id 的记录。
func mustCreateRole(t *testing.T, code string) models.Role {
	t.Helper()
	role := models.Role{Name: code, Code: code, Status: 1}
	if err := database.DB.Create(&role).Error; err != nil {
		t.Fatalf("创建角色 %s 失败: %v", code, err)
	}
	return role
}

// mustCreateUser 建用户（指定 dept_id；0 表示未归属任何部门）。
//
// 必须给 OpenID 填唯一值：User.OpenID 带 `uniqueIndex`，SQLite 把空串当普通值，
// 第二次插入空串就会撞唯一索引（既有模型的行为，与本批无关，此处只做测试规避）。
func mustCreateUser(t *testing.T, username string, deptID uint) models.User {
	t.Helper()
	user := models.User{Username: username, Password: "x", DeptID: deptID, Status: 1, OpenID: "test-" + username}
	if err := database.DB.Create(&user).Error; err != nil {
		t.Fatalf("创建用户 %s 失败: %v", username, err)
	}
	return user
}

// bindUserRole 绑定用户角色。
func bindUserRole(t *testing.T, userID, roleID uint) {
	t.Helper()
	if err := database.DB.Create(&models.UserRole{UserID: userID, RoleID: roleID}).Error; err != nil {
		t.Fatalf("绑定角色失败 user=%d role=%d: %v", userID, roleID, err)
	}
}

// assertTerminates 断言 fn 在有限时间内返回（用于「脏数据成环不得挂死」）。
func assertTerminates(t *testing.T, what string, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("%s 在 2s 内未返回：visited 防环失效，可能死循环", what)
	}
}

// Test_DepartmentCRUDAndTree 覆盖：三级树创建、扁平列表、树组装、子树回填、上级校验。
func Test_DepartmentCRUDAndTree(t *testing.T) {
	setupTestDB(t)

	a := mustCreateDept(t, "A", 0)
	b := mustCreateDept(t, "B", a.ID)
	c := mustCreateDept(t, "C", b.ID)

	list, err := GetDepartmentList()
	if err != nil {
		t.Fatalf("GetDepartmentList 失败: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("期望 3 个部门，实际 %d", len(list))
	}

	tree := BuildDepartmentTree(list)
	if len(tree) != 1 {
		t.Fatalf("期望 1 个根节点，实际 %d", len(tree))
	}
	if tree[0].ID != a.ID || len(tree[0].Children) != 1 || tree[0].Children[0].ID != b.ID {
		t.Fatalf("一级→二级组装错误: %+v", tree[0])
	}
	if children := tree[0].Children[0].Children; len(children) != 1 || children[0].ID != c.ID {
		t.Fatalf("三级组装错误: %+v", tree[0].Children[0])
	}
	if len(tree[0].Children[0].Children[0].Children) != 0 {
		t.Fatalf("叶子节点不应有 children")
	}

	sub := CollectDeptSubtree(list, a.ID)
	assertSameIDSet(t, "A 的子树", sub, []uint{a.ID, b.ID, c.ID})
	// 三级上级回填：从 C 反向能沿 parent_id 找到 B 与 A。
	if got := parentChain(list, c.ID); len(got) != 2 || got[0] != b.ID || got[1] != a.ID {
		t.Fatalf("三级上级回填错误，期望 [B A]，实际 %v", got)
	}

	// 上级不存在时拒绝创建（不建物理外键，引用完整性靠服务层兜）。
	if err := CreateDepartment(&models.Department{Name: "orphan", ParentID: 999999}); err == nil {
		t.Fatalf("上级部门不存在时应拒绝创建")
	}
	if err := CreateDepartment(&models.Department{Name: "  ", ParentID: 0}); err == nil {
		t.Fatalf("空部门名应被拒绝")
	}
}

// Test_DepartmentCycleRejected 覆盖：把部门挂到自己的下级之下被拒、挂到自己被拒，且库内不变。
func Test_DepartmentCycleRejected(t *testing.T) {
	setupTestDB(t)

	a := mustCreateDept(t, "A", 0)
	b := mustCreateDept(t, "B", a.ID)
	c := mustCreateDept(t, "C", b.ID)

	err := UpdateDepartment(a.ID, DepartmentPatch{Name: strPtr("A"), ParentID: uintPtr(c.ID)})
	if err == nil || !strings.Contains(err.Error(), "不能把部门挂到自己的下级之下") {
		t.Fatalf("期望成环被拒，实际 err=%v", err)
	}
	err = UpdateDepartment(a.ID, DepartmentPatch{Name: strPtr("A"), ParentID: uintPtr(a.ID)})
	if err == nil {
		t.Fatalf("把自己挂到自己之下应被拒绝")
	}

	var reloaded models.Department
	if err := database.DB.First(&reloaded, a.ID).Error; err != nil {
		t.Fatalf("重新读取 A 失败: %v", err)
	}
	if reloaded.ParentID != 0 || reloaded.Name != "A" {
		t.Fatalf("成环被拒后库内不应有变更，实际 parent_id=%d name=%s", reloaded.ParentID, reloaded.Name)
	}

	// 合法的移动（B 挪到根下）必须成功，且能写回零值 parent_id。
	if err := UpdateDepartment(b.ID, DepartmentPatch{ParentID: uintPtr(0)}); err != nil {
		t.Fatalf("合法移动失败: %v", err)
	}
	var moved models.Department
	if err := database.DB.First(&moved, b.ID).Error; err != nil || moved.ParentID != 0 {
		t.Fatalf("parent_id 未写回 0: err=%v parent_id=%d", err, moved.ParentID)
	}
}

// Test_DepartmentPartialUpdate 是 2.1 改部分更新语义后的两条针对性断言：
// ① 未传列保持原值（含 created_at 不得被写零）；
// ② parent_id / status / sort 三个零值必须能落库（指针入参的动机）。
func Test_DepartmentPartialUpdate(t *testing.T) {
	setupTestDB(t)

	dept := models.Department{
		Name:   "A",
		Leader: "张三",
		Phone:  "13800000000",
		Email:  "a@corp.com",
		Sort:   7,
		Status: 1,
	}
	if err := CreateDepartment(&dept); err != nil {
		t.Fatalf("创建部门失败: %v", err)
	}
	var original models.Department
	if err := database.DB.First(&original, dept.ID).Error; err != nil {
		t.Fatalf("读取原始行失败: %v", err)
	}

	// ① 只传 name：其余列（leader/phone/email/sort/created_at）必须一字不动。
	if err := UpdateDepartment(dept.ID, DepartmentPatch{Name: strPtr("A-改名")}); err != nil {
		t.Fatalf("部分更新失败: %v", err)
	}
	var afterName models.Department
	if err := database.DB.First(&afterName, dept.ID).Error; err != nil {
		t.Fatalf("重新读取失败: %v", err)
	}
	if afterName.Name != "A-改名" {
		t.Fatalf("name 未更新，实际 %q", afterName.Name)
	}
	if afterName.Leader != "张三" || afterName.Phone != "13800000000" || afterName.Email != "a@corp.com" || afterName.Sort != 7 {
		t.Fatalf("未传列被抹掉了：%+v", afterName)
	}
	if !afterName.CreatedAt.Equal(original.CreatedAt) || afterName.CreatedAt.IsZero() {
		t.Fatalf("created_at 被写零/改写：原 %v，现 %v", original.CreatedAt, afterName.CreatedAt)
	}

	// ② 三个零值必须分别能落库（拆成三次独立更新，避免「一次都传所以互相掩盖」）。
	// status = 0：禁用部门。
	if err := UpdateDepartment(dept.ID, DepartmentPatch{Status: intPtr(0)}); err != nil {
		t.Fatalf("写 status=0 失败: %v", err)
	}
	// sort = 0：排序归零。
	if err := UpdateDepartment(dept.ID, DepartmentPatch{Sort: intPtr(0)}); err != nil {
		t.Fatalf("写 sort=0 失败: %v", err)
	}
	// parent_id = 0：把部门移到根下（不校验上级存在性，也不触发成环检测）。
	if err := UpdateDepartment(dept.ID, DepartmentPatch{ParentID: uintPtr(0)}); err != nil {
		t.Fatalf("写 parent_id=0 失败: %v", err)
	}
	var afterZero models.Department
	if err := database.DB.First(&afterZero, dept.ID).Error; err != nil {
		t.Fatalf("重新读取失败: %v", err)
	}
	if afterZero.ParentID != 0 {
		t.Fatalf("parent_id 未写回 0，实际 %d", afterZero.ParentID)
	}
	if afterZero.Status != 0 {
		t.Fatalf("status 未写回 0，实际 %d", afterZero.Status)
	}
	if afterZero.Sort != 0 {
		t.Fatalf("sort 未写回 0，实际 %d", afterZero.Sort)
	}
	if !afterZero.CreatedAt.Equal(original.CreatedAt) {
		t.Fatalf("写零值不得改动 created_at：原 %v，现 %v", original.CreatedAt, afterZero.CreatedAt)
	}
	if afterZero.Email != "a@corp.com" {
		t.Fatalf("本次未传 email，不应被改动，实际 %q", afterZero.Email)
	}

	// 空 patch：无字段可改，返回 nil 且库里不变。
	if err := UpdateDepartment(dept.ID, DepartmentPatch{}); err != nil {
		t.Fatalf("空 patch 不应报错，实际 %v", err)
	}

	// 不存在的部门。
	if err := UpdateDepartment(999999, DepartmentPatch{Name: strPtr("x")}); err == nil ||
		!strings.Contains(err.Error(), "部门不存在") {
		t.Fatalf("不存在的部门应返回「部门不存在」，实际 err=%v", err)
	}
}

// strPtr / uintPtr / intPtr 是部分更新用例里的取址helper。
func strPtr(v string) *string { return &v }
func uintPtr(v uint) *uint    { return &v }
func intPtr(v int) *int       { return &v }

// Test_DepartmentDeleteGuards 覆盖：有子部门被拒、有用户归属被拒、无阻碍删除成功。
func Test_DepartmentDeleteGuards(t *testing.T) {
	setupTestDB(t)

	a := mustCreateDept(t, "A", 0)
	b := mustCreateDept(t, "B", a.ID)

	if err := DeleteDepartment(a.ID); err == nil || !strings.Contains(err.Error(), "下级部门") {
		t.Fatalf("有子部门时应拒绝删除，实际 err=%v", err)
	}

	user := mustCreateUser(t, "u1", b.ID)
	if err := DeleteDepartment(b.ID); err == nil || !strings.Contains(err.Error(), "用户") {
		t.Fatalf("有用户归属时应拒绝删除，实际 err=%v", err)
	}

	if err := database.DB.Delete(&models.User{}, user.ID).Error; err != nil {
		t.Fatalf("删除测试用户失败: %v", err)
	}
	if err := DeleteDepartment(b.ID); err != nil {
		t.Fatalf("无阻碍删除应成功，实际 err=%v", err)
	}
	var count int64
	database.DB.Model(&models.Department{}).Where("id = ?", b.ID).Count(&count)
	if count != 0 {
		t.Fatalf("删除后仍存在该部门")
	}
}

// Test_DepartmentSubtreeEdges 覆盖：A→B→C→D 全量、rootID=0 空集、穿透 status=0、
// 人造环不挂死（含 BuildDepartmentTree）。
func Test_DepartmentSubtreeEdges(t *testing.T) {
	setupTestDB(t)

	a := mustCreateDept(t, "A", 0)
	b := mustCreateDept(t, "B", a.ID)
	c := mustCreateDept(t, "C", b.ID)
	d := mustCreateDept(t, "D", c.ID)

	list, err := GetDepartmentList()
	if err != nil {
		t.Fatalf("GetDepartmentList 失败: %v", err)
	}
	assertSameIDSet(t, "A 的四级子树", CollectDeptSubtree(list, a.ID), []uint{a.ID, b.ID, c.ID, d.ID})
	assertSameIDSet(t, "rootID=0", CollectDeptSubtree(list, 0), nil)

	// 中间层禁用不得截断子树（禁用只影响「能否选为新归属」）。
	if err := database.DB.Model(&models.Department{}).Where("id = ?", c.ID).Update("status", 0).Error; err != nil {
		t.Fatalf("禁用部门失败: %v", err)
	}
	list, _ = GetDepartmentList()
	assertSameIDSet(t, "穿透 status=0 的子树", CollectDeptSubtree(list, a.ID), []uint{a.ID, b.ID, c.ID, d.ID})

	// 人为造环 P1 ↔ P2：绕过服务层直接写库（服务层会拒绝成环）。
	p1 := mustCreateDept(t, "P1", 0)
	p2 := mustCreateDept(t, "P2", p1.ID)
	if err := database.DB.Model(&models.Department{}).Where("id = ?", p1.ID).Update("parent_id", p2.ID).Error; err != nil {
		t.Fatalf("造环失败: %v", err)
	}

	list, _ = GetDepartmentList()
	var got []uint
	assertTerminates(t, "CollectDeptSubtree 遍历成环数据", func() {
		got = CollectDeptSubtree(list, p1.ID)
	})
	assertSameIDSet(t, "环内可达集合", got, []uint{p1.ID, p2.ID})

	assertTerminates(t, "BuildDepartmentTree 组装成环数据", func() {
		_ = BuildDepartmentTree(list)
	})
}

// Test_DepartmentUserPreload 覆盖：User.Dept 关联可 Preload（迁移期用 -:migration 跳过了
// 物理外键，必须确认只读关联没被一起跳过）。
func Test_DepartmentUserPreload(t *testing.T) {
	setupTestDB(t)

	a := mustCreateDept(t, "A", 0)
	user := mustCreateUser(t, "u1", a.ID)

	var loaded models.User
	if err := database.DB.Preload("Dept").First(&loaded, user.ID).Error; err != nil {
		t.Fatalf("Preload Dept 失败: %v", err)
	}
	if loaded.Dept == nil || loaded.Dept.ID != a.ID || loaded.Dept.Name != "A" {
		t.Fatalf("Preload Dept 结果错误: %+v", loaded.Dept)
	}
}

// assertSameIDSet 断言两个 id 集合（忽略顺序与重复）一致。
func assertSameIDSet(t *testing.T, what string, got, want []uint) {
	t.Helper()
	gotSet := make(map[uint]int, len(got))
	for _, id := range got {
		gotSet[id]++
	}
	wantSet := make(map[uint]int, len(want))
	for _, id := range want {
		wantSet[id]++
	}
	if len(gotSet) != len(wantSet) {
		t.Fatalf("%s 集合不一致：期望 %v，实际 %v", what, want, got)
	}
	for id, n := range wantSet {
		if gotSet[id] != n {
			t.Fatalf("%s 集合不一致：期望 %v，实际 %v", what, want, got)
		}
	}
	for _, id := range got {
		if id == 0 {
			t.Fatalf("%s 结果集合中不得含 0（0 是根标记，混入 IN 会放行全部无部门数据）：%v", what, got)
		}
	}
}

// parentChain 沿 parent_id 向上回溯，返回上级 id 链（不含自身）。
func parentChain(list []models.Department, id uint) []uint {
	byID := make(map[uint]models.Department, len(list))
	for _, dept := range list {
		byID[dept.ID] = dept
	}
	var chain []uint
	cur := byID[id].ParentID
	for cur != 0 {
		chain = append(chain, cur)
		cur = byID[cur].ParentID
	}
	return chain
}
