// Package guard 三端共享工具层护栏：把「各端 src/shared 必须是 packages/shared/src 的副本」
// 编译成会失败的静态检查。
//
// 背景：共享层靠脚本生成到三端，若有人图快直接改某端的生成文件（或改完源忘记
// 重跑 sync），三端就会悄悄分叉——这正是 lfd-crm 里 utils/barber.js 漂移的老路。
// 本护栏用 sha256 判定副本一致性：源文件改过而没同步 → 红；生成文件被手改 → 红。
package guard

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func sharedSourceDir() string {
	return filepath.Join(projectRoot(), "packages", "shared", "src")
}

func sharedTargets() []string {
	return []string{
		filepath.Join(projectRoot(), "frontend", "src", "shared"),
		filepath.Join(projectRoot(), "mobile", "src", "shared"),
		filepath.Join(projectRoot(), "miniapp", "src", "shared"),
	}
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func listJSFiles(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("读取目录失败 %s: %v", dir, err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".js") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	return files
}

// splitGenerated 拆出生成文件的头三行与正文。头格式固定为：
//
//	// AUTO-GENERATED FILE. DO NOT EDIT.
//	// source: packages/shared/src/money.js
//	// sha256: <hex>
//	<空行>
//	<正文>
func splitGenerated(content string) (header []string, body string, ok bool) {
	parts := strings.SplitN(content, "\n", 4)
	if len(parts) < 4 {
		return nil, "", false
	}
	return parts[:3], strings.TrimPrefix(parts[3], "\n"), true
}

func TestSharedSync(t *testing.T) {
	srcDir := sharedSourceDir()
	sources := listJSFiles(t, srcDir)
	if len(sources) == 0 {
		t.Fatalf("共享源目录为空：%s（三端工具层是基座标配，不得删除）", srcDir)
	}

	for _, target := range sharedTargets() {
		rel := func(p string) string {
			return strings.TrimPrefix(p, projectRoot()+string(os.PathSeparator))
		}

		// 1) 目标目录与源文件集合必须一一对应
		targetFiles := listJSFiles(t, target)
		if strings.Join(targetFiles, ",") != strings.Join(sources, ",") {
			t.Errorf("%s 的文件集合与源不一致：源=%v 目标=%v（请运行 node scripts/sync-shared.mjs）",
				rel(target), sources, targetFiles)
			continue
		}

		for _, name := range sources {
			srcBytes, err := os.ReadFile(filepath.Join(srcDir, name))
			if err != nil {
				t.Fatalf("读取源文件 %s 失败: %v", name, err)
			}
			srcHash := sha256Hex(srcBytes)

			raw, err := os.ReadFile(filepath.Join(target, name))
			if err != nil {
				t.Errorf("读取生成文件 %s/%s 失败: %v", rel(target), name, err)
				continue
			}

			header, body, ok := splitGenerated(string(raw))
			if !ok || len(header) < 3 {
				t.Errorf("%s/%s 缺少生成头（三行），可能被手工创建或覆盖", rel(target), name)
				continue
			}
			if !strings.Contains(header[0], "AUTO-GENERATED FILE. DO NOT EDIT.") {
				t.Errorf("%s/%s 生成头缺少 AUTO-GENERATED 标记", rel(target), name)
			}

			wantSource := "// source: packages/shared/src/" + name
			if header[1] != wantSource {
				t.Errorf("%s/%s 生成头 source 行错误：%q，期望 %q", rel(target), name, header[1], wantSource)
			}

			wantHashLine := "// sha256: " + srcHash
			if header[2] != wantHashLine {
				t.Errorf("%s/%s 生成头 sha256 与源文件不一致（源已更新但未同步？请运行 node scripts/sync-shared.mjs）",
					rel(target), name)
			}

			if got := sha256Hex([]byte(body)); got != srcHash {
				t.Errorf("%s/%s 正文与源文件不一致（生成文件被手改，或源已更新但未同步）",
					rel(target), name)
			}
		}
	}
}
