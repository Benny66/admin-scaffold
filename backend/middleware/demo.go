package middleware

import (
	"net/http"
	"strings"

	"base-backend/config"
	"base-backend/utils"

	"github.com/gin-gonic/gin"
)

// 演示模式（demo mode）写操作拦截。
//
// 演示站是给客户随便点的：允许看、允许演示业务新增与修改，但不许把数据改坏。
// 这份策略是「资源段 + HTTP 方法」的二维矩阵，规则集中在下面三张表里，
// 新增系统级资源时只加一行，不要写 if 链。
//
// 拦截发生在中间件层而不是控制器里：所有需登录路由都挂在 router 的 protected
// 组，这里接一次线，未来新增的模块自动受保护——这正是「下一次开发也要适配」
// 的落地方式（见根 AGENTS.md 第 7 节）。
//
// 返回 HTTP 423（Locked）而不是 403：三端共享请求工厂把 403 归一成
// 「没有权限执行此操作」，会让人误以为账号没权限；423 落在工厂的通用错误分支，
// 服务端 message 会原样 toast 出来，前端零改动即可「保留按钮、点击提示」。

// demoReadOnlyResources 演示模式下只读的资源段（/api/ 后第一段）。
// 系统管理的增删改一律禁止，任何账号（含 admin）都不例外——
// 演示环境里 admin 能改数据就失去了只读的意义。
var demoReadOnlyResources = map[string]bool{
	"users":       true,
	"roles":       true,
	"permissions": true,
	"departments": true,
	"logs":        true,
}

// demoCreateAllowedResources 演示模式下允许「新增」但仍禁止改删的资源段。
// 字典是用户明确口径里的例外：演示时可以加类型/加字典项，但不许删。
var demoCreateAllowedResources = map[string]bool{
	"dict": true,
}

// demoMethodWhitelist 演示模式下无条件放行的「方法 + 路径」。
// 只开退出登录：否则演示者无法换账号，且退出本身不写业务数据。
var demoMethodWhitelist = map[string]bool{
	http.MethodPost + " /api/auth/logout": true,
}

// 三类拦截原因：让用户一眼知道「是演示限制」而不是「我操作错了」
const (
	demoMsgReadOnly   = "演示模式：系统管理仅支持查看，不能新增、修改或删除"
	demoMsgDictDelete = "演示模式：字典可以新增，但不能修改或删除"
	demoMsgDelete     = "演示模式：演示环境不允许删除数据"
	demoMsgPassword   = "演示模式：不允许修改密码"
)

// DemoGuard 演示模式写操作拦截中间件。
//
// 未开启演示模式时直接放行，等于没挂——所以可以无条件挂在 protected 组上。
func DemoGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !config.GlobalConfig.Demo.Enabled {
			c.Next()
			return
		}

		method := c.Request.Method
		path := c.Request.URL.Path

		// 只读请求永远放行：看数据不会破坏演示
		if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
			c.Next()
			return
		}

		if demoMethodWhitelist[method+" "+path] {
			c.Next()
			return
		}

		// 修改密码单独判：它不在任何资源段下，且是演示账号最容易被害的地方
		if method == http.MethodPut && path == "/api/auth/password" {
			utils.Locked(c, demoMsgPassword)
			return
		}

		resource := demoResourceOf(path)

		if demoReadOnlyResources[resource] {
			utils.Locked(c, demoMsgReadOnly)
			return
		}

		// 字典：POST 放行（新增），PUT/PATCH/DELETE 一律拦
		if demoCreateAllowedResources[resource] {
			if method != http.MethodPost {
				utils.Locked(c, demoMsgDictDelete)
				return
			}
			c.Next()
			return
		}

		// 其余资源（业务模块）：只拦删除，新增与更新放行——演示要走得了完整流程
		if method == http.MethodDelete {
			utils.Locked(c, demoMsgDelete)
			return
		}

		c.Next()
	}
}

// demoResourceOf 取 /api/<resource>/... 里的 <resource>。
//
// 手工切而不是用 strings.Split 全量分配：路径前缀固定，只切前几段即可。
func demoResourceOf(path string) string {
	const prefix = "/api/"
	if !strings.HasPrefix(path, prefix) {
		return ""
	}
	rest := path[len(prefix):]
	if i := strings.IndexByte(rest, '/'); i >= 0 {
		return rest[:i]
	}
	return rest
}
