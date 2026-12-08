package services

import (
	"strings"

	"gorm.io/gorm"
)

// 查询助手：把 service 里成片重复的「拼条件 + Count + Offset/Limit」收成一组函数。
//
// 设计约束：
// - 只在「同一个 query」上叠加条件：Count 与 Find 必须复用同一个已套范围/条件的
//   query，另起 Model(...) 会让 total 绕过行级范围（见 user_service 的注释）。
// - 过滤函数一律「值为空就不加条件」，业务侧不再写 if kw != ""。
// - 0 与 false 是有效值，只有 nil / 空串 / 空切片才会被跳过。

// Paginate 对已套好条件的 query 分页查询：返回当前页行、总行数与错误。
//
// page / size 非法（<1）时按 1 / 20 归一，避免 Offset 为负或 LIMIT 为 0 查出空列表。
// 排序由调用方在 query 上自行 Order（Paginate 不猜业务默认序）。
func Paginate[T any](q *gorm.DB, page, size int) ([]T, int64, error) {
	page, size = normalizePage(page, size)

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	rows := make([]T, 0)
	if err := q.Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// FilterEq 等于过滤：value 为 nil 或空串时跳过。
func FilterEq(q *gorm.DB, column string, value any) *gorm.DB {
	if column == "" || value == nil {
		return q
	}
	if s, ok := value.(string); ok && s == "" {
		return q
	}
	return q.Where(column+" = ?", value)
}

// FilterLike 关键字模糊过滤：columns 任一命中即返回（整体加括号，避免与既有条件串成
// `a AND b OR c`）。keyword 去空格后为空时跳过。
func FilterLike(q *gorm.DB, columns []string, keyword string) *gorm.DB {
	kw := strings.TrimSpace(keyword)
	if kw == "" || len(columns) == 0 {
		return q
	}
	conds := make([]string, 0, len(columns))
	args := make([]any, 0, len(columns))
	like := "%" + kw + "%"
	for _, col := range columns {
		conds = append(conds, col+" LIKE ?")
		args = append(args, like)
	}
	return q.Where("("+strings.Join(conds, " OR ")+")", args...)
}

// FilterRange 时间/数值区间过滤：半开区间 [start, end)。
// 前端按「结束日补次日零点」传参，故这里用 `< end` 而不是 `<= end`。
// 两端都为空时跳过；只传一端时只加那一端。
func FilterRange(q *gorm.DB, column, start, end string) *gorm.DB {
	if column == "" {
		return q
	}
	if s := strings.TrimSpace(start); s != "" {
		q = q.Where(column+" >= ?", s)
	}
	if e := strings.TrimSpace(end); e != "" {
		q = q.Where(column+" < ?", e)
	}
	return q
}

// FilterIn IN 过滤：values 为空时跳过（不生成 `IN ()`）。
func FilterIn(q *gorm.DB, column string, values []any) *gorm.DB {
	if column == "" || len(values) == 0 {
		return q
	}
	return q.Where(column+" IN ?", values)
}

func normalizePage(page, size int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	if size > 500 {
		size = 500
	}
	return page, size
}
