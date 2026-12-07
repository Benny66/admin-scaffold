package services

import (
	"base-backend/database"
	"base-backend/models"
	"strings"
	"testing"

	"gorm.io/gorm"
)

// seedScopeUsers 造 5 行用于范围过滤测试：u1/u2 属部门 10，u3/u4 属部门 20，u5 无部门。
func seedScopeUsers(t *testing.T) (u1, u2, u3, u4, u5 models.User) {
	t.Helper()
	u1 = mustCreateUser(t, "scope-u1", 10)
	u2 = mustCreateUser(t, "scope-u2", 10)
	u3 = mustCreateUser(t, "scope-u3", 20)
	u4 = mustCreateUser(t, "scope-u4", 20)
	u5 = mustCreateUser(t, "scope-u5", 0)
	return
}

// Test_ApplyDataScopeFiltering 覆盖 3.3 的全部过滤语义。
func Test_ApplyDataScopeFiltering(t *testing.T) {
	setupTestDB(t)
	u1, _, u3, _, _ := seedScopeUsers(t)
	cols := ScopeColumns{Owner: "users.id", Dept: "users.dept_id"}

	cases := []struct {
		name  string
		scope *models.DataScope
		cols  ScopeColumns
		want  int64
	}{
		{"All 返回全量 5 行", &models.DataScope{All: true}, cols, 5},
		{"nil 必须 fail-closed 为空集", nil, cols, 0},
		{"SelfID 只命中本人 1 行", &models.DataScope{SelfID: u1.ID}, cols, 1},
		{"DeptIDs 命中对应 2 行", &models.DataScope{DeptIDs: []uint{10}}, cols, 2},
		{"SelfID ∪ DeptIDs 命中并集 3 行", &models.DataScope{SelfID: u3.ID, DeptIDs: []uint{10}}, cols, 3},
		{"空 DataScope 为空集", &models.DataScope{}, cols, 0},
		{"cols 两维留空且非 all 为空集", &models.DataScope{SelfID: u1.ID, DeptIDs: []uint{10}}, ScopeColumns{}, 0},
		{"仅 Owner 维度可用时忽略 DeptIDs", &models.DataScope{SelfID: u1.ID, DeptIDs: []uint{10}}, ScopeColumns{Owner: "users.id"}, 1},
		{"仅 Dept 维度可用时忽略 SelfID", &models.DataScope{SelfID: u1.ID, DeptIDs: []uint{10}}, ScopeColumns{Dept: "users.dept_id"}, 2},
	}

	for _, c := range cases {
		var got int64
		q := ApplyDataScope(database.DB.Model(&models.User{}), c.scope, c.cols)
		if err := q.Count(&got).Error; err != nil {
			t.Fatalf("%s: 查询失败: %v", c.name, err)
		}
		if got != c.want {
			t.Fatalf("%s: 期望 %d 行，实际 %d 行", c.name, c.want, got)
		}
	}
}

// Test_ApplyDataScopeWithExistingWhere 是 3.3 里最容易写错、也最容易变成越权的一处：
// 已有 `WHERE username LIKE ?` 时，范围条件的 OR 必须整体加括号。不加括号会渲染成
// `... AND users.id = ? OR users.dept_id IN (...)`，OR 右半边绕过所有既有条件。
func Test_ApplyDataScopeWithExistingWhere(t *testing.T) {
	setupTestDB(t)
	u1, _, _, _, _ := seedScopeUsers(t)
	cols := ScopeColumns{Owner: "users.id", Dept: "users.dept_id"}

	// 关键字命中 0 行：正确加括号时必须依然 0 行；若 OR 未加括号，部门 20 的行会漏出来。
	scope := &models.DataScope{SelfID: u1.ID, DeptIDs: []uint{20}}
	query := database.DB.Model(&models.User{}).Where("username LIKE ?", "%__scope_no_such_user__%")
	scoped := ApplyDataScope(query, scope, cols)

	var got int64
	if err := scoped.Count(&got).Error; err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if got != 0 {
		t.Fatalf("OR 条件未被括号包住：既有 WHERE 命中 0 行，但范围查询返回 %d 行（越权）", got)
	}

	sql := ApplyDataScope(
		database.DB.Model(&models.User{}).Where("username LIKE ?", "%u%"),
		scope, cols,
	).ToSQL(func(tx *gorm.DB) *gorm.DB {
		var n int64
		return tx.Count(&n)
	})
	if !strings.Contains(sql, "OR") {
		t.Fatalf("两个来源应通过 OR 连接，实际 SQL: %s", sql)
	}
	if !strings.Contains(sql, "(") || !strings.Contains(sql, ")") {
		t.Fatalf("OR 条件必须整体加括号，实际 SQL: %s", sql)
	}
	// 括号必须紧跟在既有条件的 AND 之后（ToSQL 会把参数内联，故只断言结构不断言参数）。
	if !strings.Contains(sql, " AND (") {
		t.Fatalf("OR 分组未紧跟在既有条件的 AND 之后，实际 SQL: %s", sql)
	}
	if !strings.Contains(sql, "users.id = ") || !strings.Contains(sql, "users.dept_id IN (") {
		t.Fatalf("两个来源未同时出现在 OR 分组内，实际 SQL: %s", sql)
	}
	t.Logf("叠加既有 WHERE 后的 SQL: %s", sql)
	// 说明：GORM v2 的 clause.buildExprs 本身会把含 OR 的 Expr 自动包括号（实测对照组
	// `Where("users.id = ? OR users.dept_id IN ?")` 也不会漏数据）。ApplyDataScope 仍然
	// 显式加括号是双保险：不把「OR 不得绕过既有条件」这条安全语义寄托在 ORM 的内部实现上，
	// ORM 升级或换成 Raw/Session 路径时不至于静默破防。
}

// Test_ApplyDataScopeAllPassthrough 覆盖：All=true 时不得给原 query 附加任何条件。
func Test_ApplyDataScopeAllPassthrough(t *testing.T) {
	setupTestDB(t)
	seedScopeUsers(t)

	base := database.DB.Model(&models.User{})
	scoped := ApplyDataScope(base, &models.DataScope{All: true}, ScopeColumns{Owner: "users.id", Dept: "users.dept_id"})

	var baseCount, scopedCount int64
	if err := base.Count(&baseCount).Error; err != nil {
		t.Fatalf("基准查询失败: %v", err)
	}
	if err := scoped.Count(&scopedCount).Error; err != nil {
		t.Fatalf("范围查询失败: %v", err)
	}
	if baseCount != scopedCount || baseCount != 5 {
		t.Fatalf("All=true 应原样返回 query，基准 %d 行 / 加范围 %d 行", baseCount, scopedCount)
	}
}
