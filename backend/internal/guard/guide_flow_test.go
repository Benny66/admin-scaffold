// Package guard 引导内容表护栏：把「flows.js 里引用的权限码必须在 router.go 登记过」
// 「流程 key 唯一」「校验脚本必须在位」编译成会红的静态检查。
//
// 背景：引导内容是纯配置，写错不会让构建失败——权限码拼错只会让某条流程对所有人都
// 静默消失（canAccess 返回 false），锚点删了只会让引导少一步。这些静默失败在人工点验时
// 极难发现，故与 permission_registry_test.go 同构：在 make test 阶段静态拦住。
//
// 实现：沿用 guard 包既有手法（标准库 regexp + 文件读取），不引入 JS 解析器、不跑 Node。
// 「route 能否映射到页面文件」「target 是否真在页面里」需要读前端页面，交给
// scripts/smoke-guide.mjs 负责（make smoke-guide），两边不重复。
package guard

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func frontendDir() string {
	return filepath.Join(projectRoot(), "frontend")
}

func readFlowFile(t *testing.T) string {
	t.Helper()
	p := filepath.Join(frontendDir(), "src", "guide", "flows.js")
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("读取引导内容表失败（引导能力是基座标配，不得删除）：%v", err)
	}
	return string(data)
}

// flowKeys 提取流程级 key。步骤对象不含 key 字段，故所有 key: '...' 都是流程标识。
func flowKeys(src string) []string {
	re := regexp.MustCompile(`key:\s*'([^']+)'`)
	var keys []string
	for _, m := range re.FindAllStringSubmatch(src, -1) {
		keys = append(keys, m[1])
	}
	return keys
}

// flowPermissionCodes 提取 flows.js 里所有 permission 声明（单值字符串或数组）。
func flowPermissionCodes(src string) []string {
	var codes []string
	single := regexp.MustCompile(`permission:\s*'([^']+)'`)
	for _, m := range single.FindAllStringSubmatch(src, -1) {
		codes = append(codes, m[1])
	}
	array := regexp.MustCompile(`permission:\s*\[([^\]]*)\]`)
	quoted := regexp.MustCompile(`'([^']+)'`)
	for _, m := range array.FindAllStringSubmatch(src, -1) {
		for _, q := range quoted.FindAllStringSubmatch(m[1], -1) {
			codes = append(codes, q[1])
		}
	}
	return codes
}

func TestGuideFlows(t *testing.T) {
	src := readFlowFile(t)

	if !regexp.MustCompile(`export\s+const\s+GUIDE_FLOWS\s*=\s*\[`).MatchString(src) {
		t.Fatal("flows.js 必须导出非空数组 GUIDE_FLOWS")
	}
	if !regexp.MustCompile(`export\s+const\s+GUIDE_VERSION\s*=\s*\d+`).MatchString(src) {
		t.Fatal("flows.js 必须导出数字常量 GUIDE_VERSION（版本变化后所有账号重新引导）")
	}

	keys := flowKeys(src)
	if len(keys) == 0 {
		t.Fatal("GUIDE_FLOWS 里没有任何流程 key")
	}
	seen := make(map[string]bool, len(keys))
	for _, k := range keys {
		if seen[k] {
			t.Errorf("流程 key 重复：%s（重看入口与 start(key) 会命中错流程）", k)
		}
		seen[k] = true
	}

	// 权限码必须是 router.go 登记过的；否则该流程会对所有人静默消失。
	data, err := os.ReadFile(filepath.Join(backendRoot(), "router", "router.go"))
	if err != nil {
		t.Fatalf("读取 router.go 失败: %v", err)
	}
	registered := make(map[string]bool)
	re := regexp.MustCompile(`PermissionRequired\("([^"]+)"\)`)
	for _, m := range re.FindAllStringSubmatch(string(data), -1) {
		registered[m[1]] = true
	}
	for _, code := range flowPermissionCodes(src) {
		if !registered[code] {
			t.Errorf("引导内容表引用了未登记的权限码 %q：该流程/步骤会对所有非管理员静默消失", code)
		}
	}

	// 校验脚本必须在位：它是唯一能验证「route → 页面文件 / target 真实存在」的关卡。
	script := filepath.Join(projectRoot(), "scripts", "smoke-guide.mjs")
	if _, err := os.Stat(script); err != nil {
		t.Fatalf("缺少 scripts/smoke-guide.mjs：引导内容表将无法校验 route 与 target: %v", err)
	}
	body, err := os.ReadFile(script)
	if err != nil {
		t.Fatalf("读取 scripts/smoke-guide.mjs 失败: %v", err)
	}
	if !strings.Contains(string(body), "data-tour") {
		t.Error("scripts/smoke-guide.mjs 必须校验 target 是否真以 data-tour 存在于页面中")
	}
}
