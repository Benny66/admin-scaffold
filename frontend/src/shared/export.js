// AUTO-GENERATED FILE. DO NOT EDIT.
// source: packages/shared/src/export.js
// sha256: 0465018e71638aad5c5cc4f6fcbf367bbfb91d6b675e1b510dc8141df1579dd0

// 导出能力：CSV 生成 + 浏览器下载。
//
// 设计要点：
// - toCSV 是纯函数（node 可测），输出带 UTF-8 BOM，Excel 打开中文不乱码。
// - downloadBlob 只在浏览器里工作；小程序 / node 环境不碰 URL/document，
//   调用时才检查，模块被 import 不会报错（三端共享同一份文件）。

const BOM = '\ufeff'

/**
 * 把二维数据转成 CSV 文本（含 BOM）。
 *
 * @param {Array<Object|Array>} rows 行数据；对象行按 columns.key 取值，数组行按列顺序取值
 * @param {Array<{key: string, label?: string}>|Array<string>} columns 列定义
 * @returns {string} 可直接喂给 Excel 的 CSV 文本
 */
export function toCSV(rows, columns) {
  const cols = normalizeColumns(columns)
  const header = cols.map((c) => escapeCell(c.label)).join(',')
  const lines = (rows || []).map((row) =>
    cols.map((c, i) => escapeCell(Array.isArray(row) ? row[i] : row && row[c.key])).join(','),
  )
  return BOM + [header, ...lines].join('\r\n')
}

/**
 * 把字符串 / ArrayBuffer / Blob 下载成文件。
 *
 * @param {Blob|ArrayBuffer|string|Array} data 文件内容
 * @param {string} filename 文件名（建议带扩展名）
 * @param {string} mime MIME 类型，默认 application/octet-stream
 */
export function downloadBlob(data, filename, mime = 'application/octet-stream') {
  const hasDOM = typeof document !== 'undefined' && typeof URL !== 'undefined' && typeof URL.createObjectURL === 'function'
  if (!hasDOM) {
    throw new Error('downloadBlob 只能在浏览器环境使用（小程序请用 uni.downloadFile + saveFile）')
  }
  const blob = isBlob(data) ? data : new Blob([data], { type: mime })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename || 'download'
  a.style.display = 'none'
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  // 立刻 revoke 在部分浏览器会让下载中断，放到下一轮宏任务
  setTimeout(() => URL.revokeObjectURL(url), 0)
}

/** 便捷方法：把 rows/columns 直接下载成 .csv */
export function downloadCSV(rows, columns, filename = 'export.csv') {
  downloadBlob(toCSV(rows, columns), filename, 'text/csv;charset=utf-8')
}

function isBlob(v) {
  return typeof Blob !== 'undefined' && v instanceof Blob
}

function normalizeColumns(columns) {
  return (columns || []).map((c) => (typeof c === 'string' ? { key: c, label: c } : { key: c.key, label: c.label ?? c.key }))
}

// 逗号 / 双引号 / 换行 / 前后空格 一律加引号；内部双引号翻倍。
function escapeCell(value) {
  if (value === null || value === undefined) return ''
  const s = String(value)
  if (s === '') return ''
  const needQuote = /[",\r\n]/.test(s) || s !== s.trim()
  return needQuote ? `"${s.replace(/"/g, '""')}"` : s
}
