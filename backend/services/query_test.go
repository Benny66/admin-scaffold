package services

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// queryRow 是查询助手用例的独立测试表，避免和基座 models 的迁移耦合。
type queryRow struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"column:name"`
	Status    int    `gorm:"column:status"`
	CreatedAt string `gorm:"column:created_at"`
}

func (queryRow) TableName() string { return "query_rows" }

func newQueryTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := filepath.Join(t.TempDir(), "query.db")
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("打开临时 SQLite 失败: %v", err)
	}
	if err := db.AutoMigrate(&queryRow{}); err != nil {
		t.Fatalf("建表失败: %v", err)
	}
	rows := []queryRow{
		{Name: "alice", Status: 1, CreatedAt: "2026-12-01 00:00:00"},
		{Name: "bob", Status: 0, CreatedAt: "2026-12-05 10:00:00"},
		{Name: "carol_x", Status: 1, CreatedAt: "2026-12-08 00:00:00"},
		{Name: "dave", Status: 0, CreatedAt: "2026-12-09 00:00:00"},
		{Name: "erin", Status: 1, CreatedAt: "2026-12-31 23:59:59"},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatalf("写入测试数据失败: %v", err)
	}
	return db
}

func names(rows []queryRow) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Name)
	}
	return out
}

func TestPaginateBasic(t *testing.T) {
	db := newQueryTestDB(t)

	rows, total, err := Paginate[queryRow](db.Model(&queryRow{}).Order("id ASC"), 1, 2)
	if err != nil {
		t.Fatalf("Paginate 失败: %v", err)
	}
	if total != 5 {
		t.Fatalf("total 应为 5，实际 %d", total)
	}
	if got := names(rows); len(got) != 2 || got[0] != "alice" || got[1] != "bob" {
		t.Fatalf("第 1 页应为 alice,bob，实际 %v", got)
	}

	rows, total, err = Paginate[queryRow](db.Model(&queryRow{}).Order("id ASC"), 3, 2)
	if err != nil {
		t.Fatalf("第 3 页失败: %v", err)
	}
	if total != 5 {
		t.Fatalf("分页不改变 total，实际 %d", total)
	}
	if got := names(rows); len(got) != 1 || got[0] != "erin" {
		t.Fatalf("第 3 页应为 erin，实际 %v", got)
	}
}

func TestPaginateNormalizesIllegalPages(t *testing.T) {
	db := newQueryTestDB(t)

	rows, _, err := Paginate[queryRow](db.Model(&queryRow{}).Order("id ASC"), 0, 0)
	if err != nil {
		t.Fatalf("非法分页参数不应报错: %v", err)
	}
	if len(rows) != 5 {
		t.Fatalf("page/size < 1 应归一为 1/20（全量 5 行），实际 %d 行", len(rows))
	}

	rows, _, err = Paginate[queryRow](db.Model(&queryRow{}).Order("id ASC"), -3, -1)
	if err != nil {
		t.Fatalf("负分页参数不应报错: %v", err)
	}
	if len(rows) != 5 {
		t.Fatalf("负分页参数应归一，实际 %d 行", len(rows))
	}
}

func TestPaginateEmptyResultIsEmptySlice(t *testing.T) {
	db := newQueryTestDB(t)

	rows, total, err := Paginate[queryRow](db.Model(&queryRow{}).Where("status = ?", 9), 1, 10)
	if err != nil {
		t.Fatalf("空结果不应报错: %v", err)
	}
	if total != 0 || rows == nil || len(rows) != 0 {
		t.Fatalf("空结果应返回非 nil 空切片，total=0；实际 total=%d rows=%v", total, rows)
	}
}

func TestFilterEqSkipsEmptyButKeepsZero(t *testing.T) {
	db := newQueryTestDB(t)

	// 空串跳过：不加条件
	rows, total, err := Paginate[queryRow](FilterEq(db.Model(&queryRow{}), "name", ""), 1, 10)
	if err != nil {
		t.Fatalf("FilterEq 空串失败: %v", err)
	}
	if total != 5 {
		t.Fatalf("空串应跳过条件，total 应为 5，实际 %d", total)
	}

	// 0 是有效值，不能被当成空
	rows, total, err = Paginate[queryRow](FilterEq(db.Model(&queryRow{}), "status", 0), 1, 10)
	if err != nil {
		t.Fatalf("FilterEq 0 失败: %v", err)
	}
	if total != 2 {
		t.Fatalf("status=0 应有 2 行，实际 %d（%v）", total, names(rows))
	}

	// nil 跳过
	if _, total, _ = Paginate[queryRow](FilterEq(db.Model(&queryRow{}), "status", nil), 1, 10); total != 5 {
		t.Fatalf("nil 应跳过条件，实际 total=%d", total)
	}
}

func TestFilterLikeMultiColumnAndEmpty(t *testing.T) {
	db := newQueryTestDB(t)

	rows, total, err := Paginate[queryRow](FilterLike(db.Model(&queryRow{}), []string{"name", "created_at"}, "carol"), 1, 10)
	if err != nil {
		t.Fatalf("FilterLike 失败: %v", err)
	}
	if total != 1 || names(rows)[0] != "carol_x" {
		t.Fatalf("应命中 carol_x，实际 %v", names(rows))
	}

	// 关键字为空白 → 不加条件
	if _, total, _ = Paginate[queryRow](FilterLike(db.Model(&queryRow{}), []string{"name"}, "   "), 1, 10); total != 5 {
		t.Fatalf("空白关键字应跳过，实际 total=%d", total)
	}

	// 无列 → 不加条件
	if _, total, _ = Paginate[queryRow](FilterLike(db.Model(&queryRow{}), nil, "carol"), 1, 10); total != 5 {
		t.Fatalf("空列应跳过，实际 total=%d", total)
	}
}

func TestFilterLikeWrapsOrCondition(t *testing.T) {
	db := newQueryTestDB(t)

	// 既有条件 status=1 与 LIKE 的 OR 必须整体加括号，否则会串成
	// `status = 1 AND name LIKE ... OR created_at LIKE ...` 而多查行。
	q := FilterLike(db.Model(&queryRow{}).Where("status = ?", 0), []string{"name", "created_at"}, "alice")
	rows, total, err := Paginate[queryRow](q, 1, 10)
	if err != nil {
		t.Fatalf("组合条件失败: %v", err)
	}
	if total != 0 {
		t.Fatalf("status=0 且命中 alice 应为 0 行，实际 %d（%v）", total, names(rows))
	}
}

func TestFilterRangeHalfOpen(t *testing.T) {
	db := newQueryTestDB(t)

	// 选 12-05 到 12-08：end 传次日零点（前端 dateRangeParam 口径）
	start, end := "2026-12-05 00:00:00", "2026-12-09 00:00:00"
	rows, total, err := Paginate[queryRow](FilterRange(db.Model(&queryRow{}), "created_at", start, end), 1, 10)
	if err != nil {
		t.Fatalf("FilterRange 失败: %v", err)
	}
	// 12-05 00:00 含、12-09 00:00 不含（dave 落在 end 上，必须排除）
	if total != 2 {
		t.Fatalf("半开区间应含 bob/carol_x 共 2 行，实际 %d（%v）", total, names(rows))
	}

	// 只传 start / 只传 end
	if _, total, _ = Paginate[queryRow](FilterRange(db.Model(&queryRow{}), "created_at", "2026-12-09 00:00:00", ""), 1, 10); total != 2 {
		t.Fatalf("只传 start 应命中 dave/erin 共 2 行，实际 %d", total)
	}
	if _, total, _ = Paginate[queryRow](FilterRange(db.Model(&queryRow{}), "created_at", "", "2026-12-02 00:00:00"), 1, 10); total != 1 {
		t.Fatalf("只传 end 应命中 alice 共 1 行，实际 %d", total)
	}

	// 两端都空 → 不加条件
	if _, total, _ = Paginate[queryRow](FilterRange(db.Model(&queryRow{}), "created_at", "", ""), 1, 10); total != 5 {
		t.Fatalf("两端为空应跳过，实际 %d", total)
	}
}

func TestFilterRangeEndIsExclusive(t *testing.T) {
	db := newQueryTestDB(t)

	// 恰好等于 end 的行（dave，00:00:00）不应被算进「12-08 当天」
	rows, total, err := Paginate[queryRow](
		FilterRange(db.Model(&queryRow{}), "created_at", "2026-12-08 00:00:00", "2026-12-09 00:00:00"),
		1, 10,
	)
	if err != nil {
		t.Fatalf("FilterRange 失败: %v", err)
	}
	if total != 1 || names(rows)[0] != "carol_x" {
		t.Fatalf("end 为开区间，应只有 carol_x，实际 %v", names(rows))
	}
}

func TestFilterIn(t *testing.T) {
	db := newQueryTestDB(t)

	rows, total, err := Paginate[queryRow](FilterIn(db.Model(&queryRow{}), "name", []any{"alice", "erin"}), 1, 10)
	if err != nil {
		t.Fatalf("FilterIn 失败: %v", err)
	}
	if total != 2 {
		t.Fatalf("IN 应命中 2 行，实际 %d（%v）", total, names(rows))
	}

	// 空切片跳过（不能生成 `IN ()` 这种非法 SQL）
	if _, total, _ = Paginate[queryRow](FilterIn(db.Model(&queryRow{}), "name", nil), 1, 10); total != 5 {
		t.Fatalf("空切片应跳过，实际 %d", total)
	}
}

func TestQueryHelpersChain(t *testing.T) {
	db := newQueryTestDB(t)

	q := db.Model(&queryRow{})
	q = FilterEq(q, "status", 1)
	q = FilterLike(q, []string{"name"}, "carol")
	q = FilterRange(q, "created_at", "2026-12-01 00:00:00", "2026-12-09 00:00:00")
	q = FilterIn(q, "name", []any{"alice", "carol_x", "erin"})

	rows, total, err := Paginate[queryRow](q, 1, 10)
	if err != nil {
		t.Fatalf("链式过滤失败: %v", err)
	}
	if total != 1 || names(rows)[0] != "carol_x" {
		t.Fatalf("链式条件应只剩 carol_x，实际 %v", names(rows))
	}
}

func TestQueryHelperTimeBoundaries(t *testing.T) {
	// 与前端口径对齐：跨年结束日补次日零点，仍能取到当天最后一秒
	db := newQueryTestDB(t)
	start := time.Date(2026, 12, 31, 0, 0, 0, 0, time.Local).Format("2006-01-02 15:04:05")
	end := time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local).Format("2006-01-02 15:04:05")

	rows, total, err := Paginate[queryRow](FilterRange(db.Model(&queryRow{}), "created_at", start, end), 1, 10)
	if err != nil {
		t.Fatalf("跨年区间失败: %v", err)
	}
	if total != 1 || names(rows)[0] != "erin" {
		t.Fatalf("跨年区间应命中 erin，实际 %v", names(rows))
	}
}
