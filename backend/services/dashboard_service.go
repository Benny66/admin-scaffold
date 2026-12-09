package services

import (
	"base-backend/database"
	"base-backend/models"
	"time"
)

// DashboardStat 工作台「今日统计」的一项。
//
// 只描述「展示什么」，不描述「怎么画」：值 + 单位交给前端决定文案格式，
// 避免后端拼 "共 3 条" 这类界面语言。
type DashboardStat struct {
	Key   string `json:"key"`   // 前端 config/workbench.js 用它绑定图标与权限
	Title string `json:"title"` // 展示名，如「今日新增用户」
	Value int64  `json:"value"`
	Unit  string `json:"unit"` // 条 / 个 / 人，空串表示纯数字
}

// GetTodaySummary 返回移动端工作台的今日统计。
//
// 基座只统计系统自带的表（用户 / 操作日志 / 登录日志），因此开箱即用；
// 业务模块要加自己的统计项时：在这里追加一条 Count，并同步
// mobile/src/config/workbench.js 的 stats 配置（key 必须一致）。
//
// 统计口径统一用 DayRange 半开区间 [今天 00:00, 明天 00:00)：
// 与单据号、报表的日期口径一致，避免「今天 23:59:59 的数据算到明天」。
func GetTodaySummary() ([]DashboardStat, error) {
	start, end := DayRange(time.Now())
	db := database.DB

	var newUsers int64
	if err := db.Model(&models.User{}).
		Where("created_at >= ? AND created_at < ?", start, end).
		Count(&newUsers).Error; err != nil {
		return nil, err
	}

	var totalUsers int64
	if err := db.Model(&models.User{}).Count(&totalUsers).Error; err != nil {
		return nil, err
	}

	var todayOps int64
	if err := db.Model(&models.OperationLog{}).
		Where("created_at >= ? AND created_at < ?", start, end).
		Count(&todayOps).Error; err != nil {
		return nil, err
	}

	var todayLogins int64
	if err := db.Model(&models.LoginLog{}).
		Where("created_at >= ? AND created_at < ?", start, end).
		Count(&todayLogins).Error; err != nil {
		return nil, err
	}

	return []DashboardStat{
		{Key: "today_new_users", Title: "今日新增用户", Value: newUsers, Unit: "人"},
		{Key: "total_users", Title: "用户总数", Value: totalUsers, Unit: "人"},
		{Key: "today_logins", Title: "今日登录", Value: todayLogins, Unit: "次"},
		{Key: "today_operations", Title: "今日操作", Value: todayOps, Unit: "条"},
	}, nil
}
