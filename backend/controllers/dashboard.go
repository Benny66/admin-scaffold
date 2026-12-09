package controllers

import (
	"base-backend/services"
	"base-backend/utils"
	"time"

	"github.com/gin-gonic/gin"
)

// GetDashboardSummary 工作台今日统计（移动端登录后的落地页用）。
//
// 只做鉴权与响应封装，取数全在 services.GetTodaySummary（guard 禁止 controller 碰 GORM）。
// 不接权限码：这是「登录即可看的自己系统概览」，不含跨部门的敏感明细；
// 需要更细口径的业务统计，应由业务模块自己的接口提供。
func GetDashboardSummary(c *gin.Context) {
	stats, err := services.GetTodaySummary()
	if err != nil {
		utils.Fail(c, 500, "统计失败")
		return
	}

	utils.Success(c, gin.H{
		"date":  time.Now().Format("2006-01-02"),
		"stats": stats,
	})
}
