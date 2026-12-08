// AUTO-GENERATED FILE. DO NOT EDIT.
// source: packages/shared/src/enums.js
// sha256: f2cc69351e97d790f0fbaab6fee21f2df54e2a51a3f24284def1ad6130b9fc32

// 枚举与展示口径：value ↔ label 只在这里维护一份。
// 业务新增枚举（支付方式、订单状态、来源渠道…）只需在本文件追加一行 defineEnum，
// 三端同步后同时生效；禁止在页面里再写 `status === 1 ? '启用' : '禁用'`。
//
// value 用后端真实存储值（数字或字符串），label 用展示文案。

export function defineEnum(pairs) {
  const options = pairs.map(([value, label]) => ({ value, label }))
  const labelByValue = new Map(options.map((o) => [o.value, o.label]))
  const valueByLabel = new Map(options.map((o) => [o.label, o.value]))

  return {
    options,
    // labelOf 未知 value 返回空串，避免模板里出现 undefined
    labelOf(value) {
      return labelByValue.has(value) ? labelByValue.get(value) : ''
    },
    valueOf(label) {
      return valueByLabel.has(label) ? valueByLabel.get(label) : undefined
    },
    has(value) {
      return labelByValue.has(value)
    },
  }
}

// 基座自带的用户状态（与后端 users.status 取值一致：1 启用 / 0 禁用）
export const EnumUserStatus = defineEnum([
  [1, '启用'],
  [0, '禁用'],
])

// 日志状态（operation_logs.status / login_logs.status：1 成功 / 0 失败）
export const EnumLogStatus = defineEnum([
  [1, '成功'],
  [0, '失败'],
])

// 业务枚举追加区（示例，保留注释以便业务照抄）：
// export const EnumOrderStatus = defineEnum([[0, '待支付'], [1, '已支付'], [2, '已退款']])
