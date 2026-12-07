package middleware

import (
	"base-backend/models"
	"base-backend/services"
	"base-backend/utils"

	"github.com/gin-gonic/gin"
)

// dataScopeContextKey 是 DataScope 中间件写入 gin.Context 的键名。
// 控制器一律通过 GetDataScope(c) 读取，不要直接 c.Get 硬编码字符串。
const dataScopeContextKey = "dataScope"

// DataScope 数据范围中间件：把「当前用户对 resource 的可见范围」解析出来放进 context。
//
// 使用约定（见 design 四、业务接入约定）：
//
//	userGroup.GET("",   middleware.PermissionRequired("users:view"), middleware.DataScope("users"), controllers.GetUserList)
//
// MUST 注册在 PermissionRequired 之后：先判断「能不能调这个接口」（无权限直接 403），
// 再解析「能看哪些行」。顺序颠倒会为无权限请求白跑一次范围查询，且拿不到准确的 403。
//
// 解析失败时显式返回 500 并 Abort，严禁降级为 {All: true}——静默全量是数据外泄，
// 比接口报错危险得多。失效模式必须是刺眼的。
func DataScope(resource string) gin.HandlerFunc {
	return func(c *gin.Context) {
		uid, exists := c.Get("userID")
		if !exists {
			utils.Unauthorized(c, "用户未登录")
			return
		}
		userID, ok := uid.(uint)
		if !ok {
			utils.Unauthorized(c, "用户身份信息异常")
			return
		}

		// JWTAuth 已写入 isAdmin；缺失时按非管理员处理（fail-closed，宁可算范围也不放全量）
		isAdminCtx, _ := c.Get("isAdmin")
		isAdmin, _ := isAdminCtx.(bool)

		scope, err := services.ResolveDataScope(userID, isAdmin, resource)
		if err != nil {
			// 解析失败 = 无法确定可见范围，只能报错。禁止降级为 {All: true}
			utils.Fail(c, 500, err.Error())
			c.Abort()
			return
		}

		c.Set(dataScopeContextKey, scope)
		c.Next()
	}
}

// GetDataScope 从 context 取出 DataScope 中间件解析出的范围，供控制器透传给 service。
//
// 无值时返回 nil。这个 nil 会被 services.ApplyDataScope 翻译成 `1 = 0`（空集，fail-closed）：
// 也就是说「路由漏挂 DataScope 中间件」或「控制器忘传 scope」的表现是**列表立刻空掉**，
// 而不是静默拿到全量数据。这是整套设计里唯一刻意「坏就坏得明显」的地方，不要把它改成宽松处理。
// 不受限只能由显式的 &models.DataScope{All: true} 表达。
func GetDataScope(c *gin.Context) *models.DataScope {
	v, exists := c.Get(dataScopeContextKey)
	if !exists {
		return nil
	}
	scope, ok := v.(*models.DataScope)
	if !ok || scope == nil {
		return nil
	}
	return scope
}
