package services

import (
	"base-backend/database"
	"base-backend/models"
	"strings"
	"testing"
)

// seedUsersForScope 造 10 个用户：3 个属部门 100，7 个属部门 200。
func seedUsersForScope(t *testing.T) (inScope []models.User, deptID, otherDeptID uint) {
	t.Helper()
	deptID = 100
	otherDeptID = 200
	for i := 0; i < 3; i++ {
		inScope = append(inScope, mustCreateUser(t, "scope-in-"+string(rune('a'+i)), deptID))
	}
	for i := 0; i < 7; i++ {
		mustCreateUser(t, "scope-out-"+string(rune('a'+i)), otherDeptID)
	}
	return inScope, deptID, otherDeptID
}

// Test_UserListCountAndFindShareScopedQuery 是「Count 与 Find 复用同一个已套范围的 query」
// 的唯一硬证据：全表 10 行、范围放行 3 行时，total 必须也是 3（不是 10）。
func Test_UserListCountAndFindShareScopedQuery(t *testing.T) {
	setupTestDB(t)
	inScope, deptID, _ := seedUsersForScope(t)

	scope := &models.DataScope{DeptIDs: []uint{deptID}}
	list, total, err := GetUserList(1, 20, "", scope)
	if err != nil {
		t.Fatalf("GetUserList 失败: %v", err)
	}
	if total != 3 {
		t.Fatalf("total 必须是收窄后的 3（若为 10 说明 Count 另起了一个未套范围的 query），实际 %d", total)
	}
	if len(list) != 3 {
		t.Fatalf("期望 3 条列表，实际 %d", len(list))
	}

	// 分页不得影响 total：pageSize=2 时 total 仍是 3。
	list, total, err = GetUserList(1, 2, "", scope)
	if err != nil {
		t.Fatalf("GetUserList 失败: %v", err)
	}
	if total != 3 || len(list) != 2 {
		t.Fatalf("分页场景期望 total=3 / len=2，实际 total=%d / len=%d", total, len(list))
	}

	// 对照：显式 All=true 才是全量 10 行。
	_, allTotal, err := GetUserList(1, 20, "", &models.DataScope{All: true})
	if err != nil {
		t.Fatalf("GetUserList 失败: %v", err)
	}
	if allTotal != 10 {
		t.Fatalf("All=true 应返回全量 10 行，实际 %d", allTotal)
	}

	// 对照：nil scope 必须 fail-closed 为空集（漏挂中间件时列表立刻空掉）。
	nilList, nilTotal, err := GetUserList(1, 20, "", nil)
	if err != nil {
		t.Fatalf("GetUserList 失败: %v", err)
	}
	if nilTotal != 0 || len(nilList) != 0 {
		t.Fatalf("nil scope 必须是空集，实际 total=%d len=%d", nilTotal, len(nilList))
	}

	// SelfID 来源：只命中本人 1 行。
	selfList, selfTotal, err := GetUserList(1, 20, "", &models.DataScope{SelfID: inScope[0].ID})
	if err != nil {
		t.Fatalf("GetUserList 失败: %v", err)
	}
	if selfTotal != 1 || len(selfList) != 1 || selfList[0].ID != inScope[0].ID {
		t.Fatalf("SelfID 应只命中本人，实际 total=%d list=%+v", selfTotal, selfList)
	}
}

// Test_UserGetRespectsScope 覆盖：范围外与不存在同一条「用户不存在」，且在范围内能 Preload 部门。
func Test_UserGetRespectsScope(t *testing.T) {
	setupTestDB(t)
	dept := mustCreateDept(t, "范围外部门", 0)
	inDept := mustCreateDept(t, "范围内部门", 0)
	outside := mustCreateUser(t, "get-outside", dept.ID)
	inside := mustCreateUser(t, "get-inside", inDept.ID)

	scope := &models.DataScope{DeptIDs: []uint{inDept.ID}}

	if _, err := GetUser(outside.ID, scope); err == nil || !strings.Contains(err.Error(), "用户不存在") {
		t.Fatalf("范围外应返回「用户不存在」，实际 err=%v", err)
	}
	// 不存在的 id 必须与范围外一字不差，否则可探测记录是否存在。
	if _, err := GetUser(999999, scope); err == nil || err.Error() != "用户不存在" {
		t.Fatalf("不存在应返回「用户不存在」，实际 err=%v", err)
	}

	got, err := GetUser(inside.ID, scope)
	if err != nil {
		t.Fatalf("范围内应可读取，实际 err=%v", err)
	}
	if got.Dept == nil || got.Dept.ID != inDept.ID {
		t.Fatalf("GetUser 应 Preload 部门，实际 %+v", got.Dept)
	}

	// 显式 All=true 才是全量（管理员 / 无规则）。
	if _, err := GetUser(outside.ID, &models.DataScope{All: true}); err != nil {
		t.Fatalf("All=true 应可读取范围外用户，实际 err=%v", err)
	}
	// nil 必须 fail-closed：连自己都读不到，这是刻意的刺眼失效。
	if _, err := GetUser(inside.ID, nil); err == nil {
		t.Fatalf("nil scope 必须 fail-closed，不得返回任何行")
	}
}

// Test_UserCreateUpdateDeptValidation 覆盖 dept_id 的写入与校验语义。
func Test_UserCreateUpdateDeptValidation(t *testing.T) {
	setupTestDB(t)

	enabled := mustCreateDept(t, "启用部门", 0)
	disabled := mustCreateDept(t, "禁用部门", 0)
	if err := database.DB.Model(&models.Department{}).Where("id = ?", disabled.ID).Update("status", 0).Error; err != nil {
		t.Fatalf("禁用部门失败: %v", err)
	}

	// dept_id = 0：未归属，放行。
	u1 := &models.User{Username: "create-nodept", Status: 1, OpenID: "openid-create-nodept"}
	if err := CreateUser(u1, nil, 0); err != nil {
		t.Fatalf("dept_id=0 应放行，实际 %v", err)
	}
	if u1.DeptID != 0 {
		t.Fatalf("dept_id 应为 0，实际 %d", u1.DeptID)
	}

	// dept_id > 0 且存在且启用：成功并落库。
	u2 := &models.User{Username: "create-dept", Status: 1, OpenID: "openid-create-dept"}
	if err := CreateUser(u2, nil, enabled.ID); err != nil {
		t.Fatalf("合法部门应创建成功，实际 %v", err)
	}
	var created models.User
	if err := database.DB.First(&created, u2.ID).Error; err != nil || created.DeptID != enabled.ID {
		t.Fatalf("dept_id 未落库: err=%v dept_id=%d", err, created.DeptID)
	}

	// 不存在 / 已禁用：同一条可读错误。
	u3 := &models.User{Username: "create-bad-dept", Status: 1, OpenID: "openid-create-bad"}
	err := CreateUser(u3, nil, 999999)
	if err == nil || !strings.Contains(err.Error(), "所属部门不存在或已禁用") {
		t.Fatalf("不存在的部门应报错，实际 %v", err)
	}
	u4 := &models.User{Username: "create-disabled-dept", Status: 1, OpenID: "openid-create-disabled"}
	err = CreateUser(u4, nil, disabled.ID)
	if err == nil || !strings.Contains(err.Error(), "所属部门不存在或已禁用") {
		t.Fatalf("禁用部门应报错，实际 %v", err)
	}

	// UpdateUser：nil 不动、传 0 清空、传非法值报错且不改库。
	if err := UpdateUser(created.ID, map[string]interface{}{"real_name": "改名"}, nil, nil); err != nil {
		t.Fatalf("不传 dept_id 应成功，实际 %v", err)
	}
	var afterNil models.User
	database.DB.First(&afterNil, created.ID)
	if afterNil.DeptID != enabled.ID || afterNil.RealName != "改名" {
		t.Fatalf("未传 dept_id 时不应改动归属：dept_id=%d real_name=%s", afterNil.DeptID, afterNil.RealName)
	}

	if err := UpdateUser(created.ID, map[string]interface{}{}, nil, uintPtr(0)); err != nil {
		t.Fatalf("传 dept_id=0 应成功，实际 %v", err)
	}
	var afterClear models.User
	database.DB.First(&afterClear, created.ID)
	if afterClear.DeptID != 0 {
		t.Fatalf("dept_id=0 应清空归属，实际 %d", afterClear.DeptID)
	}

	if err := UpdateUser(created.ID, map[string]interface{}{}, nil, uintPtr(disabled.ID)); err == nil ||
		!strings.Contains(err.Error(), "所属部门不存在或已禁用") {
		t.Fatalf("改派到禁用部门应报错，实际 %v", err)
	}
	var afterBad models.User
	database.DB.First(&afterBad, created.ID)
	if afterBad.DeptID != 0 {
		t.Fatalf("校验失败不得改动库，实际 dept_id=%d", afterBad.DeptID)
	}
}
