package guard

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// ==================== 数据权限接线护栏 ====================
//
// 本文件把「新模块接入数据权限时漏挂 DataScope 中间件」这一最危险的失效模式
// 编译成红灯。漏挂的后果不是报错，而是**静默全量**（所有人看到所有行），
// 靠人工 review 极难发现，故必须静态检查。

// dataScopeExemptResources 是「本期明确决定不接入数据范围」的只读资源清单。
//
// 规则：
//   - 按资源名**精确匹配**（map 的 key），禁止用 strings.Contains 之类的模糊放过——
//     模糊匹配会把 `user` 顺带放过 `users`，等于护栏失效；
//   - 这里的每一项都是**决策**（我们决定不接），不是**疏漏**（我们没注意）。
//     往这里加东西前先问：该资源的行级隔离诉求是不是真的不存在？
//   - 新增资源若要豁免，必须在本清单里显式登记并写明理由。
var dataScopeExemptResources = map[string]string{
	// 本期选点接入，未接入：组织架构树通常全员可见，且部门表本身就是范围解析的
	// 输入，接入会形成自指（design 五·与 initBaseData）。
	"departments": "组织架构树通常全员可见，且部门表本身是范围解析的输入，接入会形成自指",
	// 本期选点接入，未接入：字典是全局枚举数据，没有归属人/归属部门维度，
	// 收窄后只会让表单下拉框消失，属功能回归而非隔离。
	"dict": "字典是全局枚举数据，无归属人/归属部门维度",
	// 本期选点接入，未接入：操作日志/登录日志是审计数据，其可见性由 logs:view
	// 操作权限控制，本期不做行级隔离（审计场景反而要求可核查全量）。
	"logs": "审计数据由 logs:view 操作权限控制，本期不做行级隔离",
	// 本期选点接入，未接入：权限项是全局元数据（功能点清单），无归属维度。
	"permissions": "权限项是全局元数据（功能点清单），无归属维度",
	// 本期选点接入，未接入：角色是授权配置对象而非业务数据行；把角色列表收窄
	// 会让管理员看不见自己需要配置的角色，形成配置死锁。
	"roles": "角色是授权配置对象而非业务数据行，收窄会导致配置死锁",
}

var (
	// viewPermissionRe 从 `PermissionRequired("users:view")` 中解析出资源名 users。
	viewPermissionRe = regexp.MustCompile(`PermissionRequired\("([A-Za-z0-9_]+):view"\)`)
	// dataScopeCallRe 从 `middleware.DataScope("users")` 中解析出资源名 users。
	dataScopeCallRe = regexp.MustCompile(`middleware\.DataScope\("([A-Za-z0-9_]+)"\)`)
)

// Test_DataScopeWiringOnReadRoutes 接线完整性：router.go 中每条带
// `PermissionRequired("<res>:view")` 的 GET 路由，都必须在**同一行**紧跟
// `middleware.DataScope("<res>")`——除非该资源在 dataScopeExemptResources 里被显式豁免。
//
// 为什么查同一行：接入约定要求 DataScope 与 PermissionRequired 写在同一个注册语句上
// （见 design 四·①）。分开写到别的行/别的中间件变量里，说明接线方式已偏离约定，
// 静态检查无法确认顺序（先 403 再解析范围），应当报红让人来看。
func Test_DataScopeWiringOnReadRoutes(t *testing.T) {
	path := filepath.Join(backendRoot(), "router", "router.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取 %s 失败: %v", path, err)
	}

	type viewRoute struct {
		line     int
		resource string
		text     string
	}
	var routes []viewRoute
	exemptSeen := make(map[string]bool)

	for i, line := range strings.Split(string(data), "\n") {
		// 只关心「注册 GET 路由」的语句行
		if !strings.Contains(line, ".GET(") {
			continue
		}
		m := viewPermissionRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		resource := m[1]
		routes = append(routes, viewRoute{line: i + 1, resource: resource, text: strings.TrimSpace(line)})
		if _, ok := dataScopeExemptResources[resource]; ok {
			exemptSeen[resource] = true
		}
	}

	// 「不许瞎掉」：一条都没解析出来说明正则或路由写法已变更，护栏已失效，
	// 必须报错而不是静默通过（否则这条护栏形同不存在）。
	if len(routes) == 0 {
		t.Fatalf("未能从 %s 解析出任何带 `:view` 权限码的 GET 路由——"+
			"路由写法或 viewPermissionRe 可能已变更，请同步更新本护栏，禁止让它静默通过", path)
	}

	for _, r := range routes {
		if _, exempt := dataScopeExemptResources[r.resource]; exempt {
			continue
		}
		ds := dataScopeCallRe.FindStringSubmatch(r.text)
		if ds == nil || ds[1] != r.resource {
			if ds == nil {
				t.Errorf("%s:%d 资源 %q 的 GET 路由未挂 middleware.DataScope(%q)："+
					"漏挂的后果是静默返回全量数据（越权），必须紧跟 PermissionRequired 之后注册\n  该行：%s",
					path, r.line, r.resource, r.resource, r.text)
			} else {
				t.Errorf("%s:%d 资源 %q 的 GET 路由挂的是 middleware.DataScope(%q)，资源名与权限码不一致："+
					"范围会按错误资源解析（多半直接放成全量）\n  该行：%s",
					path, r.line, r.resource, ds[1], r.text)
			}
		}
	}

	// 豁免清单防腐化：登记了豁免但已无任何 `:view` 只读路由的资源说明清单过期了，
	// 留着会掩盖将来的漏挂（新加路由时以为已经豁免过）。
	for resource := range dataScopeExemptResources {
		if !exemptSeen[resource] {
			t.Errorf("dataScopeExemptResources 中的 %q 在 %s 已找不到带 `:view` 权限码的 GET 路由——"+
				"豁免清单已过期，请删除该条（防止它掩盖将来新增路由的漏挂）", resource, path)
		}
	}
}

// Test_DataScopeConstantsMatchSpec 档位常量取值锁定：models 中五档常量与
// resource 默认值 `*` 必须与 design/spec 的取值表**逐字一致**。
//
// 防的是「改名漂移」：常量值同时被规则表存量数据、解析逻辑 switch、前端下拉框
// value 引用，改一处不改另一处就会变成静默空集或档位失效。这里直接锁死字面量。
func Test_DataScopeConstantsMatchSpec(t *testing.T) {
	const file = "data_scope.go"
	path := filepath.Join(backendRoot(), "models", file)
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("解析 %s 失败: %v", path, err)
	}

	// 收集 const 声明中的字符串字面量：常量名 -> 取值
	got := make(map[string]string)
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range vs.Names {
				if i >= len(vs.Values) {
					continue
				}
				lit, ok := vs.Values[i].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				val, err := strconv.Unquote(lit.Value)
				if err != nil {
					continue
				}
				got[name.Name] = val
			}
		}
	}

	if len(got) == 0 {
		t.Fatalf("未能从 %s 解析出任何字符串常量——护栏已失效，请同步更新解析规则", path)
	}

	// 取值表来自 design 二·2.2 与 specs/data-scope/spec.md，逐字锁定
	want := map[string]string{
		"DataScopeAll":          "all",
		"DataScopeDeptAndChild": "dept_and_child",
		"DataScopeDept":         "dept",
		"DataScopeSelf":         "self",
		"DataScopeCustom":       "custom",
		"DataScopeResourceAll":  "*",
	}

	for name, wantVal := range want {
		val, ok := got[name]
		if !ok {
			t.Errorf("models/%s 缺少档位常量 %s（或已改名）——"+
				"常量名是解析逻辑、前端下拉框与护栏的共同契约，改名需同步 design/spec 与本护栏", file, name)
			continue
		}
		if val != wantVal {
			t.Errorf("models/%s 中 %s = %q，规格要求 %q——"+
				"取值漂移会让存量规则数据失效（未知档位一律 fail-closed 成空集），或让前端回显错档",
				file, name, val, wantVal)
		}
	}
}
