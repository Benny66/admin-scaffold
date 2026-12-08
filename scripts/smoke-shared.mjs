#!/usr/bin/env node
// 三端共享工具层行为校验：金额、日期区间、手机号、枚举、请求工厂。
//
// 用法：node scripts/smoke-shared.mjs（或 make smoke-shared）
// 直接跑单一源 packages/shared/src（三端副本由 backend/internal/guard/shared_sync_test.go 用 sha256 保证一致）。
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

const SCRIPTS_DIR = path.dirname(fileURLToPath(import.meta.url))
const ROOT = path.resolve(SCRIPTS_DIR, '..')

let failures = 0
async function check(name, fn) {
  try {
    await fn()
    console.log(`通过  ${name}`)
  } catch (e) {
    failures += 1
    console.error(`失败  ${name}\n      ${e && e.message ? e.message : e}`)
  }
}

function assert(cond, msg) {
  if (!cond) throw new Error(msg)
}

function assertEqual(actual, expected, msg) {
  const a = JSON.stringify(actual)
  const b = JSON.stringify(expected)
  if (a !== b) throw new Error(`${msg}｜期望 ${b}，实际 ${a}`)
}

const shared = await import(pathToFileURL(path.join(ROOT, 'packages/shared/src/index.js')).href)
const { yuan, toCents, formatYuan } = shared
const { startOfDay, addDays, formatDate, formatDateTime, toRangeParams, dateRangeParam, diffDays } = shared
const { normalizePhone, isValidMainlandPhone, maskPhone } = shared
const { defineEnum, EnumUserStatus } = shared
const { createRequest } = shared
const { toCSV, downloadBlob, downloadCSV } = shared

// ---------- 金额 ----------
await check('金额：分↔元互转与格式', () => {
  assertEqual(yuan(1999), 19.99, 'yuan(1999)')
  assertEqual(toCents(19.99), 1999, 'toCents(19.99)')
  assertEqual(toCents(0.1 + 0.2), 30, '浮点误差应收口')
  assertEqual(toCents(1.005), 101, '四舍五入')
  assertEqual(formatYuan(5), '0.05', 'formatYuan 补两位')
  assertEqual(yuan(undefined), 0, '非数字按 0')
})

// ---------- 日期区间 ----------
await check('日期：同一天区间必须变成半开区间', () => {
  const { start, end } = toRangeParams('2026-12-08', '2026-12-08')
  assertEqual(start, '2026-12-08 00:00:00', 'start 应为起始日零点')
  assertEqual(end, '2026-12-09 00:00:00', 'end 必须补到次日零点')
  assert(start < end, '同一天也不允许 start === end')
})

await check('日期：跨月与跨年边界', () => {
  assertEqual(toRangeParams('2026-12-31', '2026-12-31').end, '2027-01-01 00:00:00', '跨年')
  assertEqual(toRangeParams('2026-02-28', '2026-02-28').end, '2026-03-01 00:00:00', '跨月')
})

await check('日期：最近 N 天含今天', () => {
  const today = new Date(2026, 11, 8, 15, 30, 0)
  assertEqual(dateRangeParam(1, today), { start: '2026-12-08 00:00:00', end: '2026-12-09 00:00:00' }, '近 1 天')
  assertEqual(dateRangeParam(7, today).start, '2026-12-02 00:00:00', '近 7 天起点')
  assertEqual(diffDays('2026-12-02', '2026-12-08'), 6, '自然日差')
})

await check('日期：格式化与非法输入', () => {
  assertEqual(formatDate('2026-12-08'), '2026-12-08', 'formatDate')
  assertEqual(formatDateTime(new Date(2026, 11, 8, 9, 5, 3)), '2026-12-08 09:05:03', 'formatDateTime 补零')
  assertEqual(formatDate('not-a-date'), '', '非法输入返回空串')
  assertEqual(formatDate(startOfDay(new Date(2026, 11, 8, 23, 59))), '2026-12-08', 'startOfDay 归零')
  assertEqual(formatDate(addDays('2026-12-08', 30)), '2027-01-07', 'addDays 跨月')
})

// ---------- 手机号 ----------
await check('手机号：归一、校验、脱敏', () => {
  assertEqual(normalizePhone('+86 138-0013-8000'), '13800138000', '去 +86 与分隔符')
  assertEqual(normalizePhone('0086 13800138000'), '13800138000', '去 0086')
  assert(isValidMainlandPhone('13800138000'), '合法号应通过')
  assert(!isValidMainlandPhone('12800138000'), '第二位 2 应不通过')
  assert(!isValidMainlandPhone('1380013800'), '10 位应不通过')
  assertEqual(maskPhone('13800138000'), '138****8000', '11 位脱敏')
  assert(!maskPhone('13800138000').includes('0013'), '中间四位必须打码')
  assertEqual(maskPhone(''), '', '空输入')
})

// ---------- 枚举 ----------
await check('枚举：value↔label 双向与未知值', () => {
  assertEqual(EnumUserStatus.labelOf(1), '启用', 'labelOf(1)')
  assertEqual(EnumUserStatus.labelOf(0), '禁用', 'labelOf(0)')
  assertEqual(EnumUserStatus.labelOf(9), '', '未知值返回空串')
  assertEqual(EnumUserStatus.valueOf('禁用'), 0, 'valueOf')
  assertEqual(EnumUserStatus.options.length, 2, 'options 长度')
  const e = defineEnum([['a', 'A']])
  assert(e.has('a') && !e.has('b'), 'has 判定')
})

// ---------- 请求工厂 ----------
function fakeSend(handler) {
  const calls = []
  return {
    calls,
    send: async (req) => {
      calls.push(req)
      return handler(req)
    },
  }
}

await check('请求：自动带 token 与 baseURL，200 直接返回业务体', async () => {
  const { calls, send } = fakeSend(() => ({ status: 200, data: { code: 200, data: { ok: 1 } } }))
  const req = createRequest({ baseURL: '/api', getToken: () => 'T', send })
  const res = await req.get('/users', { params: { page: 1 } })
  assertEqual(calls[0].url, '/api/users', '应拼上 baseURL')
  assertEqual(calls[0].headers.Authorization, 'Bearer T', '应带 token')
  assertEqual(res.data, { ok: 1 }, '应返回业务 envelope')
})

await check('请求：业务码非 200 触发 onError 并 reject', async () => {
  const msgs = []
  const { send } = fakeSend(() => ({ status: 200, data: { code: 500, message: '参数错误' } }))
  const req = createRequest({ send, onError: (m) => msgs.push(m) })
  let err = null
  try {
    await req.post('/users', {})
  } catch (e) {
    err = e
  }
  assert(err && err.message === '参数错误', '应抛出业务错误')
  assertEqual(msgs, ['参数错误'], '应提示一次')
})

await check('请求：401 只触发一次 onUnauthorized，skipGlobalError 走内联', async () => {
  let unauthorized = 0
  const { send } = fakeSend(() => ({ status: 401, data: { message: '会话过期' } }))
  const req = createRequest({
    send,
    onUnauthorized: () => {
      unauthorized += 1
    },
  })
  const results = await Promise.allSettled([req.get('/a'), req.get('/b'), req.get('/c')])
  assert(results.every((r) => r.status === 'rejected'), '三个请求都应失败')
  assertEqual(unauthorized, 1, '并发 401 只弹一次')

  let err = null
  try {
    await req.post('/login', {}, { skipGlobalError: true })
  } catch (e) {
    err = e
  }
  assert(err && err.message === '会话过期', 'skip 时应返回内联错误信息')
})

await check('请求：403 与网络失败给出确定文案', async () => {
  const msgs = []
  const { send } = fakeSend(() => ({ status: 403, data: {} }))
  const req = createRequest({ send, onError: (m) => msgs.push(m) })
  await req.get('/x').catch(() => {})
  assertEqual(msgs, ['没有权限执行此操作'], '403 文案')

  const failing = createRequest({
    send: async () => {
      throw new Error('boom')
    },
    onError: (m) => msgs.push(m),
  })
  await failing.get('/y').catch(() => {})
  assertEqual(msgs[1], '网络连接失败，请检查网络', '网络失败文案')
})

await check('请求：blob 透传 data 与 headers', async () => {
  const blob = new Blob(['x'])
  const { send } = fakeSend(() => ({ status: 200, data: blob, headers: { 'content-disposition': 'attachment' } }))
  const req = createRequest({ send })
  const res = await req.get('/dict/export', { responseType: 'blob' })
  assert(res.data === blob, 'blob 应原样返回')
  assertEqual(res.headers['content-disposition'], 'attachment', 'headers 应透传')
})

await check('请求：blob 位置拿到 JSON 错误时按业务错误处理，不落成坏文件', async () => {
  const msgs = []
  const { send } = fakeSend(() => ({ status: 200, data: { code: 500, message: '导出失败' } }))
  const req = createRequest({ send, onError: (m) => msgs.push(m) })
  let err = null
  try {
    await req.get('/dict/export', { responseType: 'blob' })
  } catch (e) {
    err = e
  }
  assert(err && err.message === '导出失败', '应抛出服务端 message')
  assertEqual(msgs, ['导出失败'], '应提示一次')
})

await check('请求：缺少 send 立即抛错', () => {
  let threw = false
  try {
    createRequest({})
  } catch (e) {
    threw = true
  }
  assert(threw, '缺少 send 必须立即抛错')
})

// ---------- 导出 ----------
await check('导出：表头用中文别名，带 UTF-8 BOM', () => {
  const csv = toCSV([{ name: '张三', age: 18 }], [{ key: 'name', label: '姓名' }, { key: 'age', label: '年龄' }])
  assert(csv.startsWith('\ufeff'), '必须带 BOM，否则 Excel 打开乱码')
  assertEqual(csv.replace('\ufeff', '').split('\r\n'), ['姓名,年龄', '张三,18'], '表头与数据行')
})

await check('导出：逗号/引号/换行/null 转义', () => {
  const csv = toCSV([['a,b', 'say "hi"', 'line1\nline2', null, undefined]], ['c1', 'c2', 'c3', 'c4', 'c5'])
  const line = csv.replace('\ufeff', '').split('\r\n')[1]
  assertEqual(line, '"a,b","say ""hi""","line1\nline2",,', '转义规则')
})

await check('导出：数组行按列顺序取值，空数据只有表头', () => {
  const csv = toCSV([['x', 'y']], ['a', 'b'])
  assertEqual(csv.replace('\ufeff', '').split('\r\n'), ['a,b', 'x,y'], '数组行')
  assertEqual(toCSV([], [{ key: 'a', label: '甲' }]).replace('\ufeff', ''), '甲', '空数据只有表头')
})

await check('导出：非浏览器环境调用 downloadBlob 立即报错（不静默失败）', () => {
  let err = null
  try {
    downloadBlob(new Uint8Array([1]), 'a.csv', 'text/csv')
  } catch (e) {
    err = e
  }
  assert(err && /浏览器/.test(err.message), '应提示只能在浏览器使用')
})

await check('导出：downloadCSV 复用 downloadBlob（同样受环境限制）', () => {
  let threw = false
  try {
    downloadCSV([{ a: 1 }], ['a'], 'x.csv')
  } catch {
    threw = true
  }
  assert(threw, 'node 环境应抛错而不是静默')
})

if (failures) {
  console.error(`\n共享工具层校验未通过：${failures} 个用例失败`)
  process.exitCode = 1
} else {
  console.log('\n共享工具层校验通过')
}
