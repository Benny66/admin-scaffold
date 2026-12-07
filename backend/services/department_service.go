package services

import (
	"base-backend/database"
	"base-backend/models"
	"errors"
	"strings"
)

// DepartmentNode 部门树节点：内嵌部门本体，额外挂 children 供前端 el-table 树形渲染。
// 序列化后是「部门字段 + children」，无嵌套包装层；叶子节点不输出 children（omitempty）。
type DepartmentNode struct {
	models.Department
	Children []DepartmentNode `json:"children,omitempty"`
}

// GetDepartmentList 返回扁平全量部门。
//
// 刻意不分页：部门是百级/千级的组织数据，且树组装（BuildDepartmentTree）与子树展开
// （CollectDeptSubtree）都要求全量输入，分页会让两者拿到残缺树。
func GetDepartmentList() ([]models.Department, error) {
	var depts []models.Department
	if err := database.DB.Order("sort ASC, id ASC").Find(&depts).Error; err != nil {
		return nil, err
	}
	return depts, nil
}

// CreateDepartment 创建部门。
//
// parent_id = 0 表示挂在根下（0 是根标记，不是真实部门 id），故只在 parent_id > 0
// 时校验上级存在。不建物理外键，引用完整性在这一层兜。
func CreateDepartment(dept *models.Department) error {
	if strings.TrimSpace(dept.Name) == "" {
		return errors.New("部门名称不能为空")
	}
	if dept.ParentID != 0 {
		if err := assertDepartmentExists(dept.ParentID); err != nil {
			return errors.New("上级部门不存在")
		}
	}
	return database.DB.Create(dept).Error
}

// DepartmentPatch 部门部分更新入参：指针用来区分「没传」与「传了零值」。
//
// 用指针不是为了写法花哨，而是因为三个零值必须能写回：parent_id = 0（把部门移到根下）、
// status = 0（禁用）、sort = 0（排序归零）。若用值类型，这些零值会被当成「没传」而静默丢弃；
// 若为了写零值改回「整个结构体 + Select(\"*\") 覆盖」，则没传的列（email、sort，乃至
// created_at）会被抹成零值——两种错法都不会报错，只会静默丢数据。
type DepartmentPatch struct {
	Name     *string
	ParentID *uint
	Leader   *string
	Phone    *string
	Email    *string
	Sort     *int
	Status   *int
}

// UpdateDepartment 部分更新部门：只更新 patch 里非 nil 的列，未传列一律不动。
//
// 成环检测只在真正要改 parent_id 且目标非 0 时执行——沿目标 parent_id 向上回溯，
// 途经自身 id 即拒绝，否则会把部门挂到自己的下级之下，令整棵子树从树上脱落。
//
// updates 为空时直接返回 nil：没有任何字段要改不是错误（幂等视角下等价于已达成）。
func UpdateDepartment(id uint, patch DepartmentPatch) error {
	var existing models.Department
	if err := database.DB.First(&existing, id).Error; err != nil {
		return errors.New("部门不存在")
	}

	updates := make(map[string]interface{}, 7)
	if patch.Name != nil {
		name := strings.TrimSpace(*patch.Name)
		if name == "" {
			return errors.New("部门名称不能为空")
		}
		updates["name"] = name
	}
	if patch.ParentID != nil {
		if *patch.ParentID != 0 {
			if err := assertDepartmentExists(*patch.ParentID); err != nil {
				return errors.New("上级部门不存在")
			}
			if err := assertNoDepartmentCycle(id, *patch.ParentID); err != nil {
				return err
			}
		}
		// parent_id = 0 是合法目标（移到根下），不校验存在性。
		updates["parent_id"] = *patch.ParentID
	}
	if patch.Leader != nil {
		updates["leader"] = *patch.Leader
	}
	if patch.Phone != nil {
		updates["phone"] = *patch.Phone
	}
	if patch.Email != nil {
		updates["email"] = *patch.Email
	}
	if patch.Sort != nil {
		updates["sort"] = *patch.Sort
	}
	if patch.Status != nil {
		updates["status"] = *patch.Status
	}

	if len(updates) == 0 {
		return nil
	}

	// 用 map 走 Updates：只更新 map 里出现的列，零值照写，且 created_at 天然不受影响。
	// 不要换成「整个结构体 + Select(\"*\")」——那会把没传的列与 created_at 一起写零。
	return database.DB.Model(&models.Department{}).Where("id = ?", id).Updates(updates).Error
}

// DeleteDepartment 删除部门。
//
// 有下级或有用户归属时拒绝删除并给出可读原因（控制器转 400）：删掉后子部门的 parent_id
// 会指向不存在的 id（树断裂），用户的 dept_id 会指向不存在的部门（范围解析静默空集）。
func DeleteDepartment(id uint) error {
	var dept models.Department
	if err := database.DB.First(&dept, id).Error; err != nil {
		return errors.New("部门不存在")
	}

	var childCount int64
	if err := database.DB.Model(&models.Department{}).Where("parent_id = ?", id).Count(&childCount).Error; err != nil {
		return err
	}
	if childCount > 0 {
		return errors.New("该部门下还有下级部门，请先删除或移走下级部门")
	}

	var userCount int64
	if err := database.DB.Model(&models.User{}).Where("dept_id = ?", id).Count(&userCount).Error; err != nil {
		return err
	}
	if userCount > 0 {
		return errors.New("该部门下还有用户，请先调整这些用户的所属部门")
	}

	return database.DB.Delete(&dept).Error
}

// assertDepartmentExists 校验部门 id 是否真实存在（0 不是合法部门 id）。
func assertDepartmentExists(id uint) error {
	if id == 0 {
		return errors.New("部门不存在")
	}
	var count int64
	if err := database.DB.Model(&models.Department{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return errors.New("部门不存在")
	}
	return nil
}

// assertNoDepartmentCycle 成环检测：从 targetParentID 沿 parent_id 向上回溯，
// 若途经 id 本身则说明目标上级是自身的下级，返回错误。
//
// visited 同时兜住「存量脏数据已存在环」的情况：遇到重复节点即停止回溯，保证有限步返回。
func assertNoDepartmentCycle(id, targetParentID uint) error {
	visited := map[uint]bool{id: true}
	cur := targetParentID
	for cur != 0 {
		if visited[cur] {
			return errors.New("不能把部门挂到自己的下级之下")
		}
		visited[cur] = true

		var parent models.Department
		if err := database.DB.Select("id", "parent_id").First(&parent, cur).Error; err != nil {
			// 上级链在脏数据处中断，不可能构成含 id 的环，直接放行。
			return nil
		}
		cur = parent.ParentID
	}
	return nil
}

// BuildDepartmentTree 把扁平部门列表组装成树（根为 parent_id = 0）。
//
// parent_id 指向不存在部门的孤儿节点不会出现在结果里（不可达），这是脏数据的既定表现。
// visited 兜住「脏数据成环」：成环的节点互相是对方的子节点、从根不可达，即便被强行
// 访问也只展开一次，不会无限递归。
func BuildDepartmentTree(list []models.Department) []DepartmentNode {
	childrenOf := make(map[uint][]models.Department, len(list))
	for _, dept := range list {
		childrenOf[dept.ParentID] = append(childrenOf[dept.ParentID], dept)
	}

	visited := make(map[uint]bool, len(list))
	var build func(dept models.Department) DepartmentNode
	build = func(dept models.Department) DepartmentNode {
		visited[dept.ID] = true
		node := DepartmentNode{Department: dept}
		for _, child := range childrenOf[dept.ID] {
			if visited[child.ID] {
				continue
			}
			node.Children = append(node.Children, build(child))
		}
		return node
	}

	roots := childrenOf[0]
	tree := make([]DepartmentNode, 0, len(roots))
	for _, root := range roots {
		if visited[root.ID] {
			continue
		}
		tree = append(tree, build(root))
	}
	return tree
}

// CollectDeptSubtree 内存 BFS 收集 rootID 的子树 id 集合（含 rootID 自身）。
//
// 两条不可动摇的约定：
//  1. rootID = 0 直接返回空集，且结果集合永远不含 0。0 只是「根」标记，一旦混进
//     dept_id IN (...) 就会把全部无部门用户放行——本变更最危险的越权路径。
//  2. 遍历穿透 status = 0 的部门：禁用只表示「界面上不再可选为新归属」，不改变既有
//     归属行与其下级的可见性，否则禁用一个中间层部门会让整棵子树静默不可见。
//
// visited 兜住脏数据成环（A.parent = B、B.parent = A），保证有限步返回。
func CollectDeptSubtree(all []models.Department, rootID uint) []uint {
	if rootID == 0 {
		return []uint{}
	}

	childrenOf := make(map[uint][]uint, len(all))
	for _, dept := range all {
		childrenOf[dept.ParentID] = append(childrenOf[dept.ParentID], dept.ID)
	}

	result := make([]uint, 0, len(all))
	visited := map[uint]bool{rootID: true}
	queue := []uint{rootID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur != 0 {
			result = append(result, cur)
		}
		for _, child := range childrenOf[cur] {
			if child == 0 || visited[child] {
				continue
			}
			visited[child] = true
			queue = append(queue, child)
		}
	}
	return result
}
