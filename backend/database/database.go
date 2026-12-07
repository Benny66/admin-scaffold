package database

import (
	"base-backend/config"
	"base-backend/models"
	"log"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库实例
var DB *gorm.DB

// Init 初始化数据库连接并自动迁移建表
func Init() {
	var err error

	dbType := config.GlobalConfig.Database.Type

	switch dbType {
	case "mysql":
		dsn := config.GlobalConfig.Database.MySQL.DSN()
		log.Printf("连接 MySQL 数据库: %s@%s/%s", config.GlobalConfig.Database.MySQL.Username,
			config.GlobalConfig.Database.MySQL.Host, config.GlobalConfig.Database.MySQL.Database)
		DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
		if err != nil {
			log.Fatalf("MySQL 连接失败: %v\n请检查 config.yaml 中的 mysql 配置", err)
		}
		log.Println("MySQL 数据库连接成功")

	default: // sqlite
		dsn := config.GlobalConfig.Database.SQLite.DSN
		dir := filepath.Dir(dsn)
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("无法创建数据库目录 %s: %v", dir, err)
		}

		DB, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
		if err != nil {
			log.Fatalf("SQLite 连接失败: %v", err)
		}

		// 启用WAL模式提升SQLite并发性能
		if err := DB.Exec("PRAGMA journal_mode=WAL;").Error; err != nil {
			log.Printf("警告: 无法启用WAL模式（目录可能只读），使用默认journal模式: %v", err)
		}
		DB.Exec("PRAGMA foreign_keys=ON;")
		log.Println("SQLite 数据库连接成功")
	}

	// 临时关闭外键约束（仅 SQLite 需要），避免 AutoMigrate 重建表时外键校验失败
	if dbType == "sqlite" {
		DB.Exec("PRAGMA foreign_keys=OFF;")
	}

	// 自动迁移建表（系统管理五件套相关表）
	err = DB.AutoMigrate(
		// 【gen:migrate】
		&models.User{},
		&models.Role{},
		&models.UserRole{},
		&models.Permission{},
		&models.RolePermission{},
		&models.DictType{},
		&models.DictItem{},
		&models.OperationLog{},
		&models.LoginLog{},
		// 数据权限基座：这三张表不内嵌 BaseModel 的也要显式列出，
		// 模型完整性护栏只校验「内嵌 BaseModel 的必须注册」，漏项不会红。
		&models.Department{},
		&models.DataScopeRule{},
		&models.DataScopeRuleDepartment{},
	)
	if err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 迁移完成后重新开启外键约束（仅 SQLite）
	if dbType == "sqlite" {
		DB.Exec("PRAGMA foreign_keys=ON;")
	}

	log.Printf("数据库初始化成功，所有表已自动创建（类型: %s）", dbType)

	// 初始化基础数据
	initBaseData()
}

// initBaseData 初始化基础数据（管理员账号、默认角色、权限、字典）
func initBaseData() {
	// 创建默认角色
	var roleCount int64
	DB.Model(&models.Role{}).Count(&roleCount)
	if roleCount == 0 {
		roles := []models.Role{
			{Name: "超级管理员", Code: "admin", Description: "系统超级管理员，拥有所有权限", Status: 1},
			{Name: "普通用户", Code: "user", Description: "普通用户，只读权限", Status: 1},
		}
		DB.Create(&roles)
	}

	// 创建默认管理员用户
	var userCount int64
	DB.Model(&models.User{}).Count(&userCount)
	if userCount == 0 {
		hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		adminUser := models.User{
			Username: "admin",
			Password: string(hash),
			RealName: "系统管理员",
			Email:    "admin@company.com",
			Phone:    "13800138000",
			Status:   1,
			IsAdmin:  true,
		}
		DB.Create(&adminUser)

		// 绑定管理员角色
		var adminRole models.Role
		DB.Where("code = ?", "admin").First(&adminRole)
		if adminRole.ID > 0 {
			DB.Create(&models.UserRole{UserID: adminUser.ID, RoleID: adminRole.ID})
		}
	}

	// 创建默认权限（系统管理相关 + 各业务模块）
	// 下方权限声明块内的锚点是 make gen 注入新模块权限码的位置，同时也是 guard
	// 「权限码必须注册进 initBaseData」的提取范围起点，不要删除或改名。
	permissions := []models.Permission{
		// 【gen:permissions】
		// 用户管理权限
		{Name: "查看用户", Code: "users:view", Type: "api", Sort: 1, Status: 1},
		{Name: "创建用户", Code: "users:create", Type: "api", Sort: 2, Status: 1},
		{Name: "编辑用户", Code: "users:edit", Type: "api", Sort: 3, Status: 1},
		{Name: "删除用户", Code: "users:delete", Type: "api", Sort: 4, Status: 1},
		// 角色管理权限
		{Name: "查看角色", Code: "roles:view", Type: "api", Sort: 5, Status: 1},
		{Name: "创建角色", Code: "roles:create", Type: "api", Sort: 6, Status: 1},
		{Name: "编辑角色", Code: "roles:edit", Type: "api", Sort: 7, Status: 1},
		{Name: "删除角色", Code: "roles:delete", Type: "api", Sort: 8, Status: 1},
		// 权限管理权限
		{Name: "查看权限", Code: "permissions:view", Type: "api", Sort: 9, Status: 1},
		{Name: "创建权限", Code: "permissions:create", Type: "api", Sort: 10, Status: 1},
		{Name: "编辑权限", Code: "permissions:edit", Type: "api", Sort: 11, Status: 1},
		{Name: "删除权限", Code: "permissions:delete", Type: "api", Sort: 12, Status: 1},
		// 字典权限
		{Name: "查看字典", Code: "dict:view", Type: "api", Sort: 13, Status: 1},
		{Name: "创建字典", Code: "dict:create", Type: "api", Sort: 14, Status: 1},
		{Name: "编辑字典", Code: "dict:edit", Type: "api", Sort: 15, Status: 1},
		{Name: "删除字典", Code: "dict:delete", Type: "api", Sort: 16, Status: 1},
		// 日志权限
		{Name: "查看日志", Code: "logs:view", Type: "api", Sort: 17, Status: 1},
		// 部门管理权限
		// Sort 不写死：syncPermissions 按表内最大值递增，写死会与存量排序值撞车。
		{Name: "部门查看", Code: "departments:view", Type: "api", Status: 1},
		{Name: "部门新增", Code: "departments:create", Type: "api", Status: 1},
		{Name: "部门编辑", Code: "departments:edit", Type: "api", Status: 1},
		{Name: "部门删除", Code: "departments:delete", Type: "api", Status: 1},
	}
	syncPermissions(permissions)

	// 创建默认字典类型（通用示例，非业务绑定）
	var dictCount int64
	DB.Model(&models.DictType{}).Count(&dictCount)
	if dictCount == 0 {
		dictTypes := []models.DictType{
			{Name: "用户状态", Code: "user_status", Description: "用户启用状态", Status: 1},
			{Name: "通用状态", Code: "common_status", Description: "通用启用禁用状态", Status: 1},
		}
		DB.Create(&dictTypes)

		dictItems := []models.DictItem{
			{DictTypeID: 1, Label: "启用", Value: "1", Sort: 1, Status: 1},
			{DictTypeID: 1, Label: "禁用", Value: "0", Sort: 2, Status: 1},
			{DictTypeID: 2, Label: "是", Value: "1", Sort: 1, Status: 1},
			{DictTypeID: 2, Label: "否", Value: "0", Sort: 2, Status: 1},
		}
		DB.Create(&dictItems)
	}

	// 为超级管理员角色分配所有权限（幂等：新增权限码自动纳入，使权限管理界面完整可见）
	var adminRole models.Role
	DB.Where("code = ?", "admin").First(&adminRole)
	if adminRole.ID > 0 {
		var permissions []models.Permission
		DB.Find(&permissions)
		syncRolePermissions(adminRole.ID, permissions)
	}

	// 为「普通用户」角色分配只读权限（所有 :view），使 RBAC 可开箱演示权限差异。
	// 否则非管理员用户登录后 permissions 为空，前端菜单会被过滤得一干二净（见 design D9）。
	var userRole models.Role
	DB.Where("code = ?", "user").First(&userRole)
	if userRole.ID > 0 {
		var viewPermissions []models.Permission
		DB.Where("code LIKE ?", "%:view").Find(&viewPermissions)
		syncRolePermissions(userRole.ID, viewPermissions)
	}
}

// syncPermissions 按 code 幂等写入权限：已存在则跳过（不覆盖既有记录），不存在则创建。
//
// 刻意不使用「整批 Count()==0 才写入」的守卫——否则新增权限码对已有数据库永远不生效，
// 这正是「新模块生成后非管理员用户 403」的放大器。Sort 按当前表内最大值递增，
// 故声明里的 Sort 仅决定空库首次初始化的顺序，不会与存量排序值冲突。
func syncPermissions(permissions []models.Permission) {
	var maxSort int
	row := DB.Model(&models.Permission{}).Select("COALESCE(MAX(sort), 0)").Row()
	if err := row.Scan(&maxSort); err != nil {
		log.Printf("读取权限最大排序值失败，从 1 开始: %v", err)
		maxSort = 0
	}

	for _, perm := range permissions {
		var existing models.Permission
		if err := DB.Where("code = ?", perm.Code).First(&existing).Error; err == nil {
			continue
		}
		maxSort++
		perm.Sort = maxSort
		if err := DB.Create(&perm).Error; err != nil {
			log.Printf("初始化权限失败 %s: %v", perm.Code, err)
		}
	}
}

// syncRolePermissions 按 (role_id, permission_id) 幂等写入角色权限关联。
// 与 syncPermissions 配套：仅有 permissions 记录而缺关联，新权限码依然不生效。
func syncRolePermissions(roleID uint, permissions []models.Permission) {
	for _, perm := range permissions {
		var count int64
		DB.Model(&models.RolePermission{}).
			Where("role_id = ? AND permission_id = ?", roleID, perm.ID).Count(&count)
		if count > 0 {
			continue
		}
		if err := DB.Create(&models.RolePermission{RoleID: roleID, PermissionID: perm.ID}).Error; err != nil {
			log.Printf("分配角色权限失败 role=%d perm=%s: %v", roleID, perm.Code, err)
		}
	}
}
