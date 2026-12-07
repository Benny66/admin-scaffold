package services

import (
	"base-backend/models"
	"strings"

	"gorm.io/gorm"
)

// ScopeColumns 接入方提供的列映射：把「数据范围的抽象维度」翻译成本资源表里的真实列。
//
// 列名由接入方在代码里硬编码传入（如 "users.id" / "users.dept_id"，多表时带表名前缀），
// 不接受任何来自 HTTP 的值，因此这里不做运行时转义/白名单校验——拼接的是源码常量。
// 留空表示该资源没有这一维度（如订单表无归属人 → Owner 留空，则 self 档对它恒为空集）。
type ScopeColumns struct {
	Owner string // 归属人列，如 "users.id" / "orders.user_id"
	Dept  string // 归属部门列，如 "users.dept_id"
}

// ApplyDataScope 把已解析的数据范围拼成 GORM 条件（本变更唯一构造 SQL 条件的位置）。
//
// 判定顺序不可调换，其中「nil 走 1 = 0」是整套设计里唯一刻意「坏就坏得明显」的地方：
//
//  1. scope != nil && scope.All → 原样返回，不受限只能由显式 `All: true` 表达；
//  2. scope == nil → `1 = 0`。漏挂中间件或忘传参数必须表现为列表立刻空掉，
//     而不是静默拿到全量——这是最危险的失效模式，必须刺眼；
//  3. 否则按可用维度拼原子条件（SelfID>0 且 Owner 非空 / DeptIDs 非空且 Dept 非空）；
//     两个原子都拼不出来 → 同样是 `1 = 0`（空集，不放行任何行）；
//  4. 多个原子用 OR 连接并整体加括号，避免与调用方已有的 WHERE 条件发生优先级争夺。
func ApplyDataScope(db *gorm.DB, scope *models.DataScope, cols ScopeColumns) *gorm.DB {
	if db == nil {
		return nil
	}

	// 不受限：只能是显式的 All=true。
	if scope != nil && scope.All {
		return db
	}

	// fail-closed：nil 一律空集。
	if scope == nil {
		return db.Where("1 = 0")
	}

	atoms := make([]string, 0, 2)
	args := make([]interface{}, 0, 2)
	if scope.SelfID > 0 && cols.Owner != "" {
		atoms = append(atoms, cols.Owner+" = ?")
		args = append(args, scope.SelfID)
	}
	if len(scope.DeptIDs) > 0 && cols.Dept != "" {
		atoms = append(atoms, cols.Dept+" IN ?")
		args = append(args, scope.DeptIDs)
	}

	switch len(atoms) {
	case 0:
		// 空集：既非 all，又没有可用维度（或该资源不支持这些档位），不放行任何行。
		return db.Where("1 = 0")
	case 1:
		return db.Where(atoms[0], args...)
	default:
		// 必须整体加括号：调用方常有 `WHERE name LIKE ?` 之类的既有条件，
		// 不加括号会变成 `... AND owner = ? OR dept IN (...)`，OR 的右半边绕过所有条件，
		// 直接把越权条件降级成「额外过滤」——这是本变更最隐蔽的越权路径。
		return db.Where("("+strings.Join(atoms, " OR ")+")", args...)
	}
}
