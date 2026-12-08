// AUTO-GENERATED FILE. DO NOT EDIT.
// source: packages/shared/src/date.js
// sha256: 7eb09af630891ef9b757193a9884a3c8fbf0e40767545f464b6f67180c0621cd

// 日期区间口径：后端所有区间比较都是半开区间 [start, end)，
// 前端若把「今天到今天」原样传成 start=end，后端一条都查不到。
// 因此所有区间参数必须经由这里：end 一律补到次日零点。
//
// 历史上三端各写一份，移动端自己补次日、PC 端没补，同一个筛选在两端结果不同。

const DAY_MS = 24 * 60 * 60 * 1000

function pad2(n) {
  return String(n).padStart(2, '0')
}

// toDate 接受 Date / 'YYYY-MM-DD' / 'YYYY-MM-DD HH:mm:ss' / 时间戳，统一成 Date。
export function toDate(value) {
  if (value instanceof Date) return new Date(value.getTime())
  if (typeof value === 'number') return new Date(value)
  if (typeof value === 'string') {
    const m = /^(\d{4})-(\d{2})-(\d{2})/.exec(value.trim())
    if (m) return new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]))
    const d = new Date(value)
    if (!Number.isNaN(d.getTime())) return d
  }
  return new Date(NaN)
}

// startOfDay 取当日零点（本地时区）。
export function startOfDay(value) {
  const d = toDate(value)
  if (Number.isNaN(d.getTime())) return d
  d.setHours(0, 0, 0, 0)
  return d
}

// addDays 加 n 天（负数即减）。用日期分量相加而非毫秒累加，规避夏令时。
export function addDays(value, n) {
  const d = toDate(value)
  if (Number.isNaN(d.getTime())) return d
  d.setDate(d.getDate() + n)
  return d
}

// formatDate 输出 YYYY-MM-DD。
export function formatDate(value) {
  const d = toDate(value)
  if (Number.isNaN(d.getTime())) return ''
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}`
}

// formatDateTime 输出 YYYY-MM-DD HH:mm:ss（后端区间参数的默认形状）。
export function formatDateTime(value) {
  const d = toDate(value)
  if (Number.isNaN(d.getTime())) return ''
  return `${formatDate(d)} ${pad2(d.getHours())}:${pad2(d.getMinutes())}:${pad2(d.getSeconds())}`
}

// toRangeParams 把用户选的「起止日期」转成后端半开区间参数：
//   start = 起始日 00:00:00
//   end   = 结束日的次日 00:00:00（而不是结束日 23:59:59，避免漏掉毫秒级记录）
//
// 选「今天到今天」时 start < end，能查到当天全部数据。
export function toRangeParams(start, end) {
  const s = startOfDay(start)
  const e = addDays(startOfDay(end), 1)
  return { start: formatDateTime(s), end: formatDateTime(e) }
}

// dateRangeParam 快捷方式：最近 days 天（含今天）的区间。
// days = 1 → 今天；days = 7 → 前 6 天 + 今天。
export function dateRangeParam(days, today = new Date()) {
  const n = Number(days)
  const span = Number.isFinite(n) && n > 0 ? Math.floor(n) : 1
  const end = addDays(startOfDay(today), 1)
  const start = addDays(end, -span)
  return { start: formatDateTime(start), end: formatDateTime(end) }
}

// diffDays 两个日期相差的自然日数（b - a），用于「近 N 天」回填。
export function diffDays(a, b) {
  const sa = startOfDay(a).getTime()
  const sb = startOfDay(b).getTime()
  if (Number.isNaN(sa) || Number.isNaN(sb)) return 0
  return Math.round((sb - sa) / DAY_MS)
}
