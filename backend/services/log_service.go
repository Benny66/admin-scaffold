package services

import (
	"base-backend/database"
	"base-backend/models"
	"time"
)

// GetOperationLogList 分页查询操作日志
func GetOperationLogList(page, pageSize int, keyword string) ([]models.OperationLog, int64, error) {
	query := database.DB.Model(&models.OperationLog{})
	query = FilterLike(query, []string{"username", "path", "module"}, keyword)
	return Paginate[models.OperationLog](query.Order("id DESC"), page, pageSize)
}

// GetLoginLogList 分页查询登录日志
func GetLoginLogList(page, pageSize int, keyword string) ([]models.LoginLog, int64, error) {
	query := database.DB.Model(&models.LoginLog{})
	query = FilterLike(query, []string{"username"}, keyword)
	return Paginate[models.LoginLog](query.Order("id DESC"), page, pageSize)
}

// ClearOperationLog 清空操作日志
func ClearOperationLog() error {
	return database.DB.Where("1 = 1").Delete(&models.OperationLog{}).Error
}

// RecordLoginLog 记录登录日志（异步）
func RecordLoginLog(userID uint, username, realName, ip, userAgent string, status int, failMsg string) {
	log := models.LoginLog{
		UserID:    userID,
		Username:  username,
		RealName:  realName,
		IP:        ip,
		UserAgent: userAgent,
		Status:    status,
		FailMsg:   failMsg,
		LoginTime: time.Now().Format("2006-01-02 15:04:05"),
	}
	go database.DB.Create(&log)
}
