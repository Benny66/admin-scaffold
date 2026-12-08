package services

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"base-backend/utils"

	"gorm.io/gorm"
)

// 单据号与流水号（serial）：把「事务内查当日最大序号 +1」从各处 service 收敛到一处。
//
// 用法（必须在事务内，Next 依赖同一事务能看到刚插入的单据）：
//
//	tx.Transaction(func(tx *gorm.DB) error {
//	    no, err := services.NextOrRetry(tx, services.EntityOrder, time.Now(), func(no string) error {
//	        return tx.Create(&models.Order{SerialNo: no, ...}).Error
//	    })
//	    ...
//	})
//
// 基座本身没有业务单据，注册表默认为空；新增一类单据只需在业务侧 init 里
// services.RegisterSerial(services.EntityOrder, "orders", "serial_no", "OD") 一行。

// Entity 单据类型标识。新增类型时在这里加一个常量，再到注册表登记表名/列名/前缀。
type Entity string

const (
	EntityOrder    Entity = "order"
	EntityRecharge Entity = "recharge"
	EntityCard     Entity = "card"
	EntityPoints   Entity = "points"
	EntityImport   Entity = "import"
)

// serialSpec 单据类型的落库位置与前缀。三者在注册表里集中一处，调用方不再手写表名。
type serialSpec struct {
	Table  string
	Column string
	Prefix string
}

var serialRegistry = map[Entity]serialSpec{}

// RegisterSerial 登记一类单据。业务在 init 里调用；重复登记同一 Entity 直接覆盖，
// 便于测试与多环境覆盖。prefix 建议 2 个大写字母，避免不同类型前缀互为前缀而串号。
func RegisterSerial(e Entity, table, column, prefix string) {
	if e == "" || table == "" || column == "" || prefix == "" {
		panic("RegisterSerial: entity/table/column/prefix 均不能为空")
	}
	if _, dup := serialRegistry[e]; dup {
		panic(fmt.Sprintf("RegisterSerial: 单据类型 %q 重复登记", e))
	}
	for other, spec := range serialRegistry {
		if spec.Prefix == prefix {
			panic(fmt.Sprintf("RegisterSerial: 前缀 %q 与 %q 重复（会导致两类单据串号）", prefix, other))
		}
	}
	serialRegistry[e] = serialSpec{Table: table, Column: column, Prefix: prefix}
}

// RegisteredEntities 返回已登记的单据类型（按字典序），用于错误提示与自检。
func RegisteredEntities() []string {
	out := make([]string, 0, len(serialRegistry))
	for e := range serialRegistry {
		out = append(out, string(e))
	}
	sort.Strings(out)
	return out
}

// DayRange 返回 t 所在自然日的半开区间 [start, end)，与后端所有日期区间口径一致。
func DayRange(t time.Time) (start, end time.Time) {
	y, m, d := t.Date()
	start = time.Date(y, m, d, 0, 0, 0, 0, t.Location())
	end = start.AddDate(0, 0, 1)
	return start, end
}

// Next 在事务内取该单据类型「当日下一个」单据号。只负责算号，不负责插入。
func Next(tx *gorm.DB, e Entity, at time.Time) (string, error) {
	spec, ok := serialRegistry[e]
	if !ok {
		return "", fmt.Errorf("未登记的单据类型 %q（已登记：%v）", e, RegisteredEntities())
	}
	if tx == nil {
		return "", errors.New("Next 必须在事务内调用：tx 不能为 nil")
	}

	dayPrefix := spec.Prefix + at.Format("20060102")

	var maxNo string
	err := tx.Table(spec.Table).
		Select(fmt.Sprintf("COALESCE(MAX(%s), '')", spec.Column)).
		Where(spec.Column+" LIKE ?", dayPrefix+"%").
		Scan(&maxNo).Error
	if err != nil {
		return "", fmt.Errorf("查询 %s 当日最大单据号失败: %w", spec.Table, err)
	}

	var seq int64
	if tail := strings.TrimPrefix(maxNo, dayPrefix); tail != "" {
		seq, err = strconv.ParseInt(tail, 10, 64)
		if err != nil {
			return "", fmt.Errorf("单据号 %q 的序号段不是数字: %w", maxNo, err)
		}
	}
	return utils.BuildSerialNo(spec.Prefix, at, seq+1), nil
}

// NextOrRetry 算号并插入；唯一索引冲突（并发抢到同一号）时重试一次。
//
// 单店并发场景下两个请求可能同时读到同一个 MAX，靠唯一索引兜底：插入失败即重算，
// 第二次一定能读到对方已提交的号。不做分布式号段分配（文档「不做什么」）。
func NextOrRetry(tx *gorm.DB, e Entity, at time.Time, insert func(no string) error) (string, error) {
	const attempts = 2
	var lastErr error
	for i := 0; i < attempts; i++ {
		no, err := Next(tx, e, at)
		if err != nil {
			return "", err
		}
		err = insert(no)
		if err == nil {
			return no, nil
		}
		if !isDuplicateKey(err) {
			return "", err
		}
		lastErr = err
	}
	return "", fmt.Errorf("单据号生成重试 %d 次仍冲突: %w", attempts, lastErr)
}

// isDuplicateKey 识别唯一索引冲突。gorm 的 ErrDuplicatedKey 需要开启 TranslateError，
// 基座未开启，故同时匹配 SQLite / MySQL 的原始错误文本。
func isDuplicateKey(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint failed") ||
		strings.Contains(msg, "duplicate entry") ||
		strings.Contains(msg, "constraint failed: unique")
}
