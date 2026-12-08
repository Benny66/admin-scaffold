// AUTO-GENERATED FILE. DO NOT EDIT.
// source: packages/shared/src/money.js
// sha256: c0a65c9e002778c072b8db6d1580fdee6ae5037207e481ead20de22621e5570e

// 金额口径：全项目唯一实现。三端（PC/H5/小程序）都用这里的 yuan / toCents，
// 禁止在各端再写一遍 `(cents / 100).toFixed(2)` —— 那是浮点误差与四舍五入分歧的来源。
//
// 约定：后端一律用「分」存储与传输（整数），前端只在展示层转「元」。

// yuan 分 → 元（数字）。非数字输入按 0 处理，避免 NaN 渗透进模板。
export function yuan(cents) {
  const n = Number(cents)
  if (!Number.isFinite(n)) return 0
  return Math.round(n) / 100
}

// toCents 元 → 分（整数）。先按 6 位小数归一再取整：
// 1.005 * 100 在二进制浮点里是 100.49999999999999，直接 Math.round 会得到 100（少一分）。
export function toCents(value) {
  const n = Number(value)
  if (!Number.isFinite(n)) return 0
  return Math.round(Number((n * 100).toFixed(6)))
}

// formatYuan 分 → 两位小数的元（字符串），用于表格与票据展示。
export function formatYuan(cents) {
  return yuan(cents).toFixed(2)
}
