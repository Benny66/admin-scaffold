package services

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const serialTestEntity Entity = "test-order"

var registerTestSerialOnce sync.Once

// newSerialTestDB 建一个临时 SQLite 与单列表，并把公司级单据类型登记好。
//
// 连接数限制为 1：SQLite 并发写会锁库，限制成单连接后并发用例变成「串行但真实」的
// 20 次取号，能稳定验证「不重号」，不会因驱动锁库产生假失败。
func newSerialTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	registerTestSerialOnce.Do(func() {
		RegisterSerial(serialTestEntity, "test_orders", "serial_no", "TST")
	})

	dsn := filepath.Join(t.TempDir(), "serial.db")
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开临时 SQLite 失败: %v", err)
	}
	if err := db.Exec(`CREATE TABLE test_orders (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		serial_no TEXT NOT NULL UNIQUE
	)`).Error; err != nil {
		t.Fatalf("建测试表失败: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("取底层连接失败: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })

	return db
}

func insertTestOrder(t *testing.T, db *gorm.DB, no string) error {
	t.Helper()
	return db.Exec("INSERT INTO test_orders (serial_no) VALUES (?)", no).Error
}

func Test_Next_SequenceAndFormat(t *testing.T) {
	db := newSerialTestDB(t)
	at := time.Date(2026, 12, 8, 10, 30, 0, 0, time.Local)

	want := []string{"TST202612080001", "TST202612080002", "TST202612080003"}
	for i, exp := range want {
		no, err := NextOrRetry(db, serialTestEntity, at, func(no string) error {
			return insertTestOrder(t, db, no)
		})
		if err != nil {
			t.Fatalf("第 %d 次取号失败: %v", i+1, err)
		}
		if no != exp {
			t.Errorf("第 %d 次取号 = %q，期望 %q", i+1, no, exp)
		}
	}
}

func Test_Next_DayBoundary(t *testing.T) {
	db := newSerialTestDB(t)
	day1 := time.Date(2026, 12, 8, 23, 59, 0, 0, time.Local)

	no, err := NextOrRetry(db, serialTestEntity, day1, func(no string) error {
		return insertTestOrder(t, db, no)
	})
	if err != nil {
		t.Fatalf("跨日前取号失败: %v", err)
	}
	if no != "TST202612080001" {
		t.Fatalf("跨日前取号 = %q，期望 TST202612080001", no)
	}

	// 次日零点后序号必须重新从 0001 开始（半开区间 [start, end)）
	day2 := time.Date(2026, 12, 9, 0, 1, 0, 0, time.Local)
	no, err = NextOrRetry(db, serialTestEntity, day2, func(no string) error {
		return insertTestOrder(t, db, no)
	})
	if err != nil {
		t.Fatalf("跨日后取号失败: %v", err)
	}
	if no != "TST202612090001" {
		t.Errorf("跨日后取号 = %q，期望 TST202612090001", no)
	}
}

func Test_DayRange_HalfOpen(t *testing.T) {
	start, end := DayRange(time.Date(2026, 12, 8, 13, 45, 0, 0, time.Local))
	if start.Hour() != 0 || start.Minute() != 0 || start.Second() != 0 {
		t.Errorf("start 未归零: %v", start)
	}
	if end.Sub(start) != 24*time.Hour {
		t.Errorf("区间长度 = %v，期望 24h", end.Sub(start))
	}
	if end.Format("20060102") != "20261209" {
		t.Errorf("end = %v，期望次日零点", end)
	}
}

func Test_Next_UnknownEntity(t *testing.T) {
	db := newSerialTestDB(t)
	if _, err := Next(db, Entity("not-registered"), time.Now()); err == nil {
		t.Fatal("未登记的单据类型必须报错")
	}
}

func Test_Next_NilTx(t *testing.T) {
	if _, err := Next(nil, serialTestEntity, time.Now()); err == nil {
		t.Fatal("tx 为 nil 时必须报错（取号必须在事务内）")
	}
}

func Test_NextOrRetry_RetryOnConflict(t *testing.T) {
	db := newSerialTestDB(t)
	at := time.Date(2026, 12, 8, 10, 0, 0, 0, time.Local)

	if err := insertTestOrder(t, db, "TST202612080001"); err != nil {
		t.Fatalf("预置 0001 失败: %v", err)
	}
	// 模拟并发对手抢先插入了 0002：本次算号会撞唯一索引，必须重试拿到 0003
	if err := insertTestOrder(t, db, "TST202612080002"); err != nil {
		t.Fatalf("预置 0002 失败: %v", err)
	}

	no, err := NextOrRetry(db, serialTestEntity, at, func(no string) error {
		return insertTestOrder(t, db, no)
	})
	if err != nil {
		t.Fatalf("冲突重试后仍失败: %v", err)
	}
	if no != "TST202612080003" {
		t.Errorf("冲突重试取号 = %q，期望 TST202612080003", no)
	}
}

func Test_NextOrRetry_Concurrent20NoDuplicate(t *testing.T) {
	db := newSerialTestDB(t)
	at := time.Date(2026, 12, 8, 9, 0, 0, 0, time.Local)

	const n = 20
	nos := make([]string, n)
	errs := make([]error, n)

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			// 按契约在事务内取号 + 落库：MAX 与 INSERT 必须同事务，否则并发下
			// 会读到同一个 MAX（单店场景靠唯一索引重试兜底，但一次重试不够多请求抢跑）
			var no string
			err := db.Transaction(func(tx *gorm.DB) error {
				var e error
				no, e = NextOrRetry(tx, serialTestEntity, at, func(no string) error {
					return tx.Exec("INSERT INTO test_orders (serial_no) VALUES (?)", no).Error
				})
				return e
			})
			nos[idx], errs[idx] = no, err
		}(i)
	}
	wg.Wait()

	seen := make(map[string]bool, n)
	for i := 0; i < n; i++ {
		if errs[i] != nil {
			t.Fatalf("并发第 %d 单失败: %v", i, errs[i])
		}
		if nos[i] == "" {
			t.Fatalf("并发第 %d 单拿到空号", i)
		}
		if seen[nos[i]] {
			t.Fatalf("并发出现重号: %s", nos[i])
		}
		seen[nos[i]] = true
	}

	var count int64
	if err := db.Table("test_orders").Count(&count).Error; err != nil {
		t.Fatalf("统计落库条数失败: %v", err)
	}
	if count != n {
		t.Fatalf("落库条数 = %d，期望 %d", count, n)
	}

	// 号段必须连续 0001..0020，不允许中间跳号
	for i := 1; i <= n; i++ {
		want := fmt.Sprintf("TST20261208%04d", i)
		if !seen[want] {
			t.Errorf("缺少单据号 %s", want)
		}
	}
}
