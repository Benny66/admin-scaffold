// AUTO-GENERATED FILE. DO NOT EDIT.
// source: packages/shared/src/phone.js
// sha256: 64a3254832ceaf3151460858d55dfd419f3d42d8113d85dfaae23444c82e0cf4

// 手机号口径：校验、归一、脱敏三件事全项目只此一份。
// 归一后再校验/存储，避免同一个号码因空格、横线、+86 前缀被判成两个用户。

const MAINLAND = /^1[3-9]\d{9}$/

// normalizePhone 去掉所有非数字字符，并把 86 国家码前缀剥掉。
// 例：'+86 138-0013-8000' → '13800138000'
export function normalizePhone(input) {
  if (input === null || input === undefined) return ''
  const digits = String(input).replace(/\D/g, '')
  if (digits.length === 13 && digits.startsWith('86')) return digits.slice(2)
  if (digits.length === 15 && digits.startsWith('0086')) return digits.slice(4)
  return digits
}

// isValidMainlandPhone 大陆手机号：1 开头、第二位 3-9、共 11 位。
export function isValidMainlandPhone(input) {
  return MAINLAND.test(normalizePhone(input))
}

// maskPhone 脱敏：11 位标准号码输出 138****8000；
// 长度异常的输入按「保留头尾、中间打码」尽力处理，绝不整串原样返回。
export function maskPhone(input) {
  const digits = normalizePhone(input)
  if (!digits) return ''
  if (digits.length === 11) {
    return `${digits.slice(0, 3)}****${digits.slice(-4)}`
  }
  if (digits.length >= 7) {
    return `${digits.slice(0, 2)}${'*'.repeat(digits.length - 6)}${digits.slice(-4)}`
  }
  if (digits.length >= 3) {
    return `${'*'.repeat(digits.length - 2)}${digits.slice(-2)}`
  }
  return '*'.repeat(digits.length)
}
