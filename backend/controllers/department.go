package controllers

import (
	"base-backend/models"
	"base-backend/services"
	"base-backend/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// 铁律（勿破）：controllers 层禁止 import gorm 与 database，条件构造只能在 services。
// 响应统一走 utils.Success / utils.Fail，禁止手写 c.JSON。
//
// 参数校验失败与删除受保护一律 utils.Fail(c, 400, ...)（HTTP 200 + code=400，
// 沿用既有响应协议；见 spec 的「越权/校验失败口径」）。

// departmentUpdateReq 更新部门的请求体。
//
// 全部字段用指针，只为区分「没传」与「传了零值」：parent_id = 0 表示移到根下、
// status = 0 表示禁用、sort = 0 表示排序归零——这三者都必须能写回库，
// 而未传的列必须保持原值（值类型无法表达这个差别，会把零值当成没传而静默丢弃）。
type departmentUpdateReq struct {
	Name     *string `json:"name"`
	ParentID *uint   `json:"parent_id"`
	Leader   *string `json:"leader"`
	Phone    *string `json:"phone"`
	Email    *string `json:"email"`
	Sort     *int    `json:"sort"`
	Status   *int    `json:"status"`
}

// GetDepartmentTree 部门树
func GetDepartmentTree(c *gin.Context) {
	list, err := services.GetDepartmentList()
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	// 树组装是纯函数，放在 services，控制器只做装配与响应。
	utils.Success(c, services.BuildDepartmentTree(list))
}

// CreateDepartment 创建部门
func CreateDepartment(c *gin.Context) {
	var req struct {
		Name     string `json:"name" binding:"required"`
		ParentID uint   `json:"parent_id"`
		Leader   string `json:"leader"`
		Phone    string `json:"phone"`
		Email    string `json:"email"`
		Sort     int    `json:"sort"`
		Status   int    `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	// 与既有 CreateUser / CreateRole 一致：未显式传 status（0）时按启用处理。
	status := req.Status
	if status == 0 {
		status = 1
	}
	dept := &models.Department{
		Name:     req.Name,
		ParentID: req.ParentID,
		Leader:   req.Leader,
		Phone:    req.Phone,
		Email:    req.Email,
		Sort:     req.Sort,
		Status:   status,
	}

	if err := services.CreateDepartment(dept); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, dept)
}

// UpdateDepartment 更新部门
func UpdateDepartment(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的部门ID")
		return
	}

	var req departmentUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	// 只把「请求里真实出现的键」映射成 patch，未传列不动。
	// 成环判定与上级存在性校验归 services，控制器不参与。
	patch := services.DepartmentPatch{
		Name:     req.Name,
		ParentID: req.ParentID,
		Leader:   req.Leader,
		Phone:    req.Phone,
		Email:    req.Email,
		Sort:     req.Sort,
		Status:   req.Status,
	}
	if err := services.UpdateDepartment(uint(id), patch); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, nil)
}

// DeleteDepartment 删除部门
func DeleteDepartment(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的部门ID")
		return
	}

	// 有下级部门或有用户归属时 services 返回可读原因，这里统一转 400。
	if err := services.DeleteDepartment(uint(id)); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, nil)
}
