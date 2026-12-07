package services

import (
	"base-backend/database"
	"base-backend/models"
	"errors"
	"sort"

	"gorm.io/gorm"
)

// RoleDataScopeDTO 角色数据范围的读写载体（GET /roles/:id/data-scope 的响应体）。
//
// 无规则时 Scope 为空串、DeptIDs 为空数组——前端据此显示「未配置（全量）」，不得
// 默认选中某一档（默认成 self 会让管理员以为已收紧，实际是配错）。
type RoleDataScopeDTO struct {
	Resource string `json:"resource"`
	Scope    string `json:"scope"`
	DeptIDs  []uint `json:"dept_ids"`
}

// validDataScopes 五档合法取值。未知档位一律拒绝（fail-closed），
// 不允许「写进库里但解析时当空集」这种静默失效。
var validDataScopes = map[string]bool{
	models.DataScopeAll:          true,
	models.DataScopeDeptAndChild: true,
	models.DataScopeDept:         true,
	models.DataScopeSelf:         true,
	models.DataScopeCustom:       true,
}

// GetRoleDataScope 读取角色的数据范围配置（本期 resource 固定为 "*"）。
func GetRoleDataScope(roleID uint) (*RoleDataScopeDTO, error) {
	dto := &RoleDataScopeDTO{
		Resource: models.DataScopeResourceAll,
		DeptIDs:  []uint{},
	}

	var rule models.DataScopeRule
	err := database.DB.Where("role_id = ? AND resource = ?", roleID, models.DataScopeResourceAll).
		First(&rule).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 未配置 = 全量可见（存量零回归），用空 scope 表达「未配置」而不是返回 "all"，
		// 否则界面上无法区分「显式配了全部数据」与「压根没配」。
		return dto, nil
	}
	if err != nil {
		return nil, err
	}
	dto.Scope = rule.Scope

	var deptIDs []uint
	if err := database.DB.Model(&models.DataScopeRuleDepartment{}).
		Where("rule_id = ?", rule.ID).
		Order("department_id ASC").
		Pluck("department_id", &deptIDs).Error; err != nil {
		return nil, err
	}
	if len(deptIDs) > 0 {
		dto.DeptIDs = deptIDs
	}
	return dto, nil
}

// SetRoleDataScope 写入角色的数据范围配置（(role_id, resource) upsert）。
//
// 落库语义：
//   - resource 由服务端固定为 "*"，不接受客户端传入（本期不按资源细分）。
//   - scope = custom 必须带非空部门集合；非 custom 档一律清空历史部门集合——否则切档后
//     残留的旧集合会在下次切回 custom 时静默生效，管理员看不到却实际收窄了范围。
//   - 档位非法时直接返回错误、不开启事务，保证「库里不得有任何变更」。
func SetRoleDataScope(roleID uint, scope string, deptIDs []uint) error {
	if !validDataScopes[scope] {
		return errors.New("无效的数据范围档位")
	}

	// 0 是「根」标记而非真实部门 id，混进 custom 集合会让范围判定失效，入口处剔除。
	ids := normalizeDeptIDs(deptIDs)
	if scope == models.DataScopeCustom && len(ids) == 0 {
		return errors.New("自定义数据范围必须至少选择一个部门")
	}

	var role models.Role
	if err := database.DB.First(&role, roleID).Error; err != nil {
		return errors.New("角色不存在")
	}

	return database.DB.Transaction(func(tx *gorm.DB) error {
		var rule models.DataScopeRule
		err := tx.Where("role_id = ? AND resource = ?", roleID, models.DataScopeResourceAll).
			First(&rule).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			rule = models.DataScopeRule{
				RoleID:   roleID,
				Resource: models.DataScopeResourceAll,
				Scope:    scope,
			}
			if err := tx.Create(&rule).Error; err != nil {
				return err
			}
		case err != nil:
			return err
		default:
			if rule.Scope != scope {
				if err := tx.Model(&rule).Update("scope", scope).Error; err != nil {
					return err
				}
			}
		}

		// 全量替换（不是增量）：先清空历史部门集合，再按当前档位决定是否插入。
		if err := tx.Where("rule_id = ?", rule.ID).
			Delete(&models.DataScopeRuleDepartment{}).Error; err != nil {
			return err
		}
		if scope != models.DataScopeCustom {
			return nil
		}

		rows := make([]models.DataScopeRuleDepartment, 0, len(ids))
		for _, deptID := range ids {
			rows = append(rows, models.DataScopeRuleDepartment{RuleID: rule.ID, DepartmentID: deptID})
		}
		return tx.Create(&rows).Error
	})
}

// normalizeDeptIDs 去重、剔除 0，并升序排序（让库内行序稳定，便于核对与测试）。
func normalizeDeptIDs(deptIDs []uint) []uint {
	seen := make(map[uint]bool, len(deptIDs))
	ids := make([]uint, 0, len(deptIDs))
	for _, id := range deptIDs {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// ResolveDataScope 解析某个用户在指定资源上的数据范围。
//
// 返回的 *models.DataScope 是「放行来源的并集」，实现顺序不可随意调整：
//  1. isAdmin 直通 {All:true}，且不查角色规则（省查询，语义上管理员本就无条件全量）；
//  2. 按 user_roles 取全部角色，不过滤 role.Status（design D9：与既有 PermissionRequired
//     口径一致，否则会出现「权限码仍生效但数据范围被收回」的错配）；
//  3. 一次查询取这些角色在 resource IN ('*', resource) 的规则，同角色两者都在时
//     资源专属覆盖 '*'；
//  4. 该用户命中不到任何规则 → {All:true}（未配置 = 现状全量，存量零回归）；
//  5. 逐条规则转放行来源（见下方 switch）；
//  6. DeptIDs 去重 + 升序后返回。
func ResolveDataScope(userID uint, isAdmin bool, resource string) (*models.DataScope, error) {
	if isAdmin {
		return &models.DataScope{All: true}, nil
	}

	var roleIDs []uint
	if err := database.DB.Model(&models.UserRole{}).
		Where("user_id = ?", userID).
		Pluck("role_id", &roleIDs).Error; err != nil {
		return nil, err
	}
	if len(roleIDs) == 0 {
		return &models.DataScope{All: true}, nil
	}

	var rules []models.DataScopeRule
	if err := database.DB.
		Where("role_id IN ? AND resource IN ?", roleIDs, []string{models.DataScopeResourceAll, resource}).
		Find(&rules).Error; err != nil {
		return nil, err
	}

	// 每个角色只保留一条生效规则：先全部按 '*' 落位，再用资源专属覆盖。
	picked := make(map[uint]models.DataScopeRule, len(roleIDs))
	for _, rule := range rules {
		if rule.Resource == models.DataScopeResourceAll {
			picked[rule.RoleID] = rule
		}
	}
	for _, rule := range rules {
		if rule.Resource == resource {
			picked[rule.RoleID] = rule
		}
	}
	if len(picked) == 0 {
		return &models.DataScope{All: true}, nil
	}

	// 只按需取数据：按部门解析时的用户 dept_id + 部门全表，custom 档的部门集合。
	needDeptTree := false
	customRuleIDs := make([]uint, 0, len(picked))
	for _, rule := range picked {
		switch rule.Scope {
		case models.DataScopeDept, models.DataScopeDeptAndChild:
			needDeptTree = true
		case models.DataScopeCustom:
			customRuleIDs = append(customRuleIDs, rule.ID)
		}
	}

	var userDeptID uint
	var allDepts []models.Department
	if needDeptTree {
		var users []models.User
		if err := database.DB.Select("id", "dept_id").Where("id = ?", userID).Find(&users).Error; err != nil {
			return nil, err
		}
		if len(users) > 0 {
			userDeptID = users[0].DeptID
		}
		if userDeptID != 0 {
			if err := database.DB.Select("id", "parent_id").Find(&allDepts).Error; err != nil {
				return nil, err
			}
		}
	}

	customDepts := make(map[uint][]uint, len(customRuleIDs))
	if len(customRuleIDs) > 0 {
		var rows []models.DataScopeRuleDepartment
		if err := database.DB.Where("rule_id IN ?", customRuleIDs).Find(&rows).Error; err != nil {
			return nil, err
		}
		for _, row := range rows {
			customDepts[row.RuleID] = append(customDepts[row.RuleID], row.DepartmentID)
		}
	}

	scope := &models.DataScope{}
	deptSet := make(map[uint]bool)
	for _, rule := range picked {
		switch rule.Scope {
		case models.DataScopeAll:
			// 最宽者生效：任一角色为 all 即整体不受限，立即短路。
			return &models.DataScope{All: true}, nil

		case models.DataScopeSelf:
			scope.SelfID = userID

		case models.DataScopeDept:
			// dept_id = 0（未归属任何部门）在「按部门」语义下无任何行满足：
			// 不产生来源（空集），绝不退化成「本人」，也绝不让 0 进 DeptIDs。
			if userDeptID == 0 {
				continue
			}
			deptSet[userDeptID] = true

		case models.DataScopeDeptAndChild:
			if userDeptID == 0 {
				continue
			}
			for _, id := range CollectDeptSubtree(allDepts, userDeptID) {
				if id != 0 {
					deptSet[id] = true
				}
			}

		case models.DataScopeCustom:
			// 精确匹配，不展开下级（design D2）：配了哪个部门就只放行哪个部门。
			for _, id := range customDepts[rule.ID] {
				if id != 0 {
					deptSet[id] = true
				}
			}

		default:
			// 未知档位不产生任何来源（fail-closed）：宁可空集，不可静默全量。
		}
	}

	if len(deptSet) > 0 {
		ids := make([]uint, 0, len(deptSet))
		for id := range deptSet {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		scope.DeptIDs = ids
	}

	return scope, nil
}
