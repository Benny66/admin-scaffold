package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"base-backend/config"

	"github.com/gin-gonic/gin"
)

// demoTestEngine 用通配路由 + DemoGuard 搭一个最小引擎。
//
// 不接真实 router / 数据库：本测试只验「资源段 + 方法」矩阵与返回码，
// 不验业务逻辑，避免启动成本与外部依赖。
func demoTestEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(DemoGuard())
	r.Any("/api/*path", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success"})
	})
	return r
}

func TestDemoGuardMatrix(t *testing.T) {
	old := config.GlobalConfig.Demo.Enabled
	config.GlobalConfig.Demo.Enabled = true
	defer func() { config.GlobalConfig.Demo.Enabled = old }()

	cases := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantMsg    string
	}{
		// 只读一律放行
		{"系统管理-列表", http.MethodGet, "/api/users", http.StatusOK, ""},
		{"系统管理-详情", http.MethodGet, "/api/roles/1", http.StatusOK, ""},
		{"日志-查询", http.MethodGet, "/api/logs/operation", http.StatusOK, ""},

		// 系统管理：写操作全拦
		{"用户-新增", http.MethodPost, "/api/users", http.StatusLocked, demoMsgReadOnly},
		{"用户-更新", http.MethodPut, "/api/users/1", http.StatusLocked, demoMsgReadOnly},
		{"用户-删除", http.MethodDelete, "/api/users/1", http.StatusLocked, demoMsgReadOnly},
		{"角色-数据范围", http.MethodPut, "/api/roles/1/data-scope", http.StatusLocked, demoMsgReadOnly},
		{"部门-删除", http.MethodDelete, "/api/departments/2", http.StatusLocked, demoMsgReadOnly},
		{"日志-清空", http.MethodDelete, "/api/logs/operation", http.StatusLocked, demoMsgReadOnly},
		{"权限-新增", http.MethodPost, "/api/permissions", http.StatusLocked, demoMsgReadOnly},

		// 字典：可新增，不可改删
		{"字典-新增类型", http.MethodPost, "/api/dict/types", http.StatusOK, ""},
		{"字典-导入项", http.MethodPost, "/api/dict/types/1/items/import", http.StatusOK, ""},
		{"字典-更新项", http.MethodPut, "/api/dict/items/1", http.StatusLocked, demoMsgDictDelete},
		{"字典-删除类型", http.MethodDelete, "/api/dict/types/1", http.StatusLocked, demoMsgDictDelete},

		// 业务模块：可增改，不可删
		{"业务-新增", http.MethodPost, "/api/orders", http.StatusOK, ""},
		{"业务-更新", http.MethodPut, "/api/orders/1", http.StatusOK, ""},
		{"业务-删除", http.MethodDelete, "/api/orders/1", http.StatusLocked, demoMsgDelete},
		{"业务-嵌套删除", http.MethodDelete, "/api/orders/1/items/2", http.StatusLocked, demoMsgDelete},

		// 认证：密码不可改，退出必须可用
		{"修改密码", http.MethodPut, "/api/auth/password", http.StatusLocked, demoMsgPassword},
		{"退出登录", http.MethodPost, "/api/auth/logout", http.StatusOK, ""},
	}

	r := demoTestEngine()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Fatalf("%s %s 期望 %d，实际 %d，body=%s", tc.method, tc.path, tc.wantStatus, w.Code, w.Body.String())
			}
			if tc.wantMsg == "" {
				return
			}
			var body struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("响应不是合法 JSON: %v, body=%s", err, w.Body.String())
			}
			if body.Code != http.StatusLocked {
				t.Errorf("业务码期望 423，实际 %d", body.Code)
			}
			if !strings.Contains(body.Message, tc.wantMsg) {
				t.Errorf("消息期望包含 %q，实际 %q", tc.wantMsg, body.Message)
			}
			if !strings.HasPrefix(body.Message, "演示模式") {
				t.Errorf("消息必须以「演示模式」开头，实际 %q", body.Message)
			}
		})
	}
}

func TestDemoGuardDisabled(t *testing.T) {
	old := config.GlobalConfig.Demo.Enabled
	config.GlobalConfig.Demo.Enabled = false
	defer func() { config.GlobalConfig.Demo.Enabled = old }()

	r := demoTestEngine()
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/api/users"},
		{http.MethodDelete, "/api/users/1"},
		{http.MethodPut, "/api/auth/password"},
		{http.MethodDelete, "/api/orders/1"},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("演示模式关闭时 %s %s 应放行，实际 %d", tc.method, tc.path, w.Code)
		}
	}
}

func TestDemoResourceOf(t *testing.T) {
	cases := map[string]string{
		"/api/users":              "users",
		"/api/users/1":            "users",
		"/api/dict/types/1/items": "dict",
		"/api/auth/password":      "auth",
		"/healthz":                "",
		"/api/":                   "",
	}
	for path, want := range cases {
		if got := demoResourceOf(path); got != want {
			t.Errorf("demoResourceOf(%q) = %q，期望 %q", path, got, want)
		}
	}
}
