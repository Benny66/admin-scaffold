package router

import (
	"base-backend/controllers"
	"base-backend/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRouter 配置所有路由
func SetupRouter(r *gin.Engine) {
	// 静态文件服务：品牌图片（logo/favicon）放在 backend/static/，通过 /static/<file> 访问
	r.Static("/static", "./static")

	// API路由组
	api := r.Group("/api")

	// ==================== 公开接口（无需鉴权）====================
	api.GET("/system/info", controllers.GetSystemInfo)

	auth := api.Group("/auth")
	{
		auth.POST("/login", controllers.Login)
		auth.POST("/mp-login", controllers.MpLogin)
		auth.POST("/logout", controllers.Logout)
	}

	// ==================== 需要JWT鉴权的接口 ====================
	protected := api.Group("")
	protected.Use(middleware.JWTAuth())
	protected.Use(middleware.OperationLogger())
	// 演示模式写操作拦截：必须挂在 JWT 之后（要知道是谁）、在业务路由之前（一处覆盖全部）。
	// 关闭演示模式时该中间件直接放行，所以无条件挂载；新模块只要注册在 protected
	// 组下就自动受保护，不需要作者知道演示模式存在（见根 AGENTS.md 第 7 节）。
	protected.Use(middleware.DemoGuard())

	// 用户相关（当前用户自身信息，无需权限码，JWT 即可）
	protected.GET("/auth/info", controllers.GetUserInfo)
	protected.PUT("/auth/password", controllers.ChangePassword)

	// 工作台（登录即可看的系统概览，见 mobile/CLAUDE.md 第 1 节）
	protected.GET("/dashboard/summary", controllers.GetDashboardSummary)

	// ==================== 系统管理（按权限码 RBAC 接线）====================
	// 用户管理
	userGroup := protected.Group("/users")
	{
		// 两条只读路由接入行级数据范围：PermissionRequired 在前（先 403，无权限时不解析范围），
		// DataScope 在后（解析可见行）。顺序不可颠倒，见 design 四·①②。
		userGroup.GET("", middleware.PermissionRequired("users:view"), middleware.DataScope("users"), controllers.GetUserList)
		userGroup.GET("/:id", middleware.PermissionRequired("users:view"), middleware.DataScope("users"), controllers.GetUser)
		userGroup.POST("", middleware.PermissionRequired("users:create"), controllers.CreateUser)
		userGroup.PUT("/:id", middleware.PermissionRequired("users:edit"), controllers.UpdateUser)
		userGroup.DELETE("/:id", middleware.PermissionRequired("users:delete"), controllers.DeleteUser)
		userGroup.PUT("/:id/password", middleware.PermissionRequired("users:edit"), controllers.ResetPassword)
		userGroup.PUT("/:id/status", middleware.PermissionRequired("users:edit"), controllers.ToggleUserStatus)
	}

	// 角色管理
	roleGroup := protected.Group("/roles")
	{
		roleGroup.GET("", middleware.PermissionRequired("roles:view"), controllers.GetRoleList)
		// 静态段 /all 必须先于参数路由 /:id 注册，否则会被 :id 吃掉
		roleGroup.GET("/all", middleware.PermissionRequired("roles:view"), controllers.GetAllRoles)
		roleGroup.GET("/:id", middleware.PermissionRequired("roles:view"), controllers.GetRole)
		roleGroup.POST("", middleware.PermissionRequired("roles:create"), controllers.CreateRole)
		roleGroup.PUT("/:id", middleware.PermissionRequired("roles:edit"), controllers.UpdateRole)
		roleGroup.DELETE("/:id", middleware.PermissionRequired("roles:delete"), controllers.DeleteRole)
		// 角色数据范围配置：resource 由服务端固定为 "*"，不接受客户端传入
		roleGroup.GET("/:id/data-scope", middleware.PermissionRequired("roles:view"), controllers.GetRoleDataScope)
		roleGroup.PUT("/:id/data-scope", middleware.PermissionRequired("roles:edit"), controllers.SetRoleDataScope)
	}

	// 部门管理
	// 只读的 /departments/tree 本期不接入数据范围：组织架构通常全员可见，
	// 且部门表本身就是范围解析的输入，接入会形成自指（design 五·与 initBaseData）。
	deptGroup := protected.Group("/departments")
	{
		deptGroup.GET("/tree", middleware.PermissionRequired("departments:view"), controllers.GetDepartmentTree)
		deptGroup.POST("", middleware.PermissionRequired("departments:create"), controllers.CreateDepartment)
		deptGroup.PUT("/:id", middleware.PermissionRequired("departments:edit"), controllers.UpdateDepartment)
		deptGroup.DELETE("/:id", middleware.PermissionRequired("departments:delete"), controllers.DeleteDepartment)
	}

	// 权限管理
	permGroup := protected.Group("/permissions")
	{
		permGroup.GET("", middleware.PermissionRequired("permissions:view"), controllers.GetPermissionList)
		permGroup.GET("/all", middleware.PermissionRequired("permissions:view"), controllers.GetAllPermissions)
		permGroup.GET("/:id", middleware.PermissionRequired("permissions:view"), controllers.GetPermission)
		permGroup.POST("", middleware.PermissionRequired("permissions:create"), controllers.CreatePermission)
		permGroup.PUT("/:id", middleware.PermissionRequired("permissions:edit"), controllers.UpdatePermission)
		permGroup.DELETE("/:id", middleware.PermissionRequired("permissions:delete"), controllers.DeletePermission)
		permGroup.GET("/role/:roleID", middleware.PermissionRequired("permissions:view"), controllers.GetRolePermissions)
		permGroup.POST("/role/:roleID/assign", middleware.PermissionRequired("permissions:edit"), controllers.AssignPermissionsToRole)
	}

	// 日志管理
	logGroup := protected.Group("/logs")
	{
		logGroup.GET("/operation", middleware.PermissionRequired("logs:view"), controllers.GetOperationLogList)
		logGroup.GET("/login", middleware.PermissionRequired("logs:view"), controllers.GetLoginLogList)
		// 清空操作日志属于破坏性高危操作，仅超级管理员可执行
		logGroup.DELETE("/operation", middleware.AdminRequired(), controllers.ClearOperationLog)
	}

	// 字典管理
	dictGroup := protected.Group("/dict")
	{
		dictGroup.GET("/types", middleware.PermissionRequired("dict:view"), controllers.GetDictTypeList)
		// 全量导出：静态段 /types/export 需先于 /types/:id 注册，避免被参数路由抢占
		dictGroup.GET("/types/export", middleware.PermissionRequired("dict:view"), controllers.ExportAllDictTypes)
		dictGroup.GET("/types/:id", middleware.PermissionRequired("dict:view"), controllers.GetDictType)
		dictGroup.GET("/types/:id/items/export", middleware.PermissionRequired("dict:view"), controllers.ExportDictItems)
		dictGroup.POST("/types/:id/items/import", middleware.PermissionRequired("dict:create"), controllers.ImportDictItems)
		dictGroup.POST("/types", middleware.PermissionRequired("dict:create"), controllers.CreateDictType)
		dictGroup.PUT("/types/:id", middleware.PermissionRequired("dict:edit"), controllers.UpdateDictType)
		dictGroup.DELETE("/types/:id", middleware.PermissionRequired("dict:delete"), controllers.DeleteDictType)
		dictGroup.GET("/items", middleware.PermissionRequired("dict:view"), controllers.GetDictItemList)
		dictGroup.POST("/items", middleware.PermissionRequired("dict:create"), controllers.CreateDictItem)
		dictGroup.PUT("/items/:id", middleware.PermissionRequired("dict:edit"), controllers.UpdateDictItem)
		dictGroup.DELETE("/items/:id", middleware.PermissionRequired("dict:delete"), controllers.DeleteDictItem)
		dictGroup.GET("/code/:code", middleware.PermissionRequired("dict:view"), controllers.GetDictItemsByCode)
	}

	// 【gen:routes】

	// 静态托管前端产物（dist/dist-mobile 存在时启用，SPA 回退）
	setupStaticServing(r)
}
