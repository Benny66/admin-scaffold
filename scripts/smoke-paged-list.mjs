#!/usr/bin/env node
// usePagedList 行为校验：在 Node 里直接跑组合式函数（只依赖 vue 的 ref/reactive，不需要 DOM）。
//
// 用法：node scripts/smoke-paged-list.mjs（或 make smoke-list）
//
// 覆盖：默认参数与空值省略、omitEmpty:false、自定义分页参数名、
//       search 回首屏、reset 还原原型并移除新增键、竞态只认最后一次、
//       异常上抛且 loading 复位、immediate 首屏失败不产生未捕获异常、
//       漏传 fetcher 立即抛错，以及已改造页面的脚本行数不增加。
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

const SCRIPTS_DIR = path.dirname(fileURLToPath(import.meta.url))
const ROOT = path.resolve(SCRIPTS_DIR, '..')
const FRONTEND = path.join(ROOT, 'frontend')

let failures = 0
function check(name, fn) {
  return Promise.resolve()
    .then(fn)
    .then(() => console.log(`通过  ${name}`))
    .catch((e) => {
      failures += 1
      console.error(`失败  ${name}\n      ${e && e.message ? e.message : e}`)
    })
}

function assert(cond, msg) {
  if (!cond) throw new Error(msg)
}

function assertEqual(actual, expected, msg) {
  const a = JSON.stringify(actual)
  const b = JSON.stringify(expected)
  if (a !== b) throw new Error(`${msg}｜期望 ${b}，实际 ${a}`)
}

const { usePagedList } = await import(
  pathToFileURL(path.join(FRONTEND, 'src/composables/usePagedList.js')).href
)

// ---------- 行为用例 ----------

await check('默认参数与空值省略：未填条件不进请求', async () => {
  const calls = []
  const p = usePagedList({
    fetcher: async (params) => {
      calls.push(params)
      return { data: { list: [{ id: 1 }], total: 1 } }
    },
    query: { keyword: '', status: null, owner: 0 },
    pageSize: 20,
    immediate: false,
  })
  await p.fetch()
  assertEqual(calls[0], { page: 1, page_size: 20 }, '空值应被省略')
  assertEqual(p.list.value, [{ id: 1 }], 'list 应取 data.list')
  assertEqual(p.total.value, 1, 'total 应取 data.total')
})

await check('omitEmpty:false 时 0 与空串原样传入', async () => {
  const calls = []
  const p = usePagedList({
    fetcher: async (params) => {
      calls.push(params)
      return { data: { list: [], total: 0 } }
    },
    query: { status: 0, keyword: '' },
    omitEmpty: false,
    immediate: false,
  })
  await p.fetch()
  assertEqual(calls[0], { status: 0, keyword: '', page: 1, page_size: 10 }, '关闭省略后应原样传入')
})

await check('分页参数名可配置', async () => {
  const calls = []
  const p = usePagedList({
    fetcher: async (params) => {
      calls.push(params)
      return { list: [], total: 0 }
    },
    pageKey: 'pageNum',
    pageSizeKey: 'pageSize',
    immediate: false,
  })
  await p.fetch()
  assertEqual(calls[0], { pageNum: 1, pageSize: 10 }, '应使用自定义参数名')
  assert(!('page' in calls[0]), '不应再出现 page')
})

await check('search 回到第 1 页；handlePageChange 只翻页', async () => {
  const calls = []
  const p = usePagedList({
    fetcher: async (params) => {
      calls.push({ ...params })
      return { data: { list: [], total: 100 } }
    },
    query: { keyword: '' },
    immediate: false,
  })
  await p.handlePageChange(3)
  assertEqual(calls.at(-1).page, 3, '翻页应带第 3 页')
  p.query.keyword = 'abc'
  await p.search()
  assertEqual(calls.at(-1), { keyword: 'abc', page: 1, page_size: 10 }, '查询应回首屏并带上条件')
})

await check('reset 还原原型并移除后来新增的键', async () => {
  const calls = []
  const p = usePagedList({
    fetcher: async (params) => {
      calls.push({ ...params })
      return { data: { list: [], total: 0 } }
    },
    query: { keyword: '' },
    immediate: false,
  })
  p.query.keyword = 'abc'
  p.query.tempStatus = 1
  await p.handlePageChange(4)
  await p.reset()
  assertEqual(p.query.keyword, '', '关键字应还原')
  assert(!('tempStatus' in p.query), '原型外的键应被移除')
  assertEqual(calls.at(-1), { page: 1, page_size: 10 }, '重置后请求应只剩分页参数')
})

await check('竞态：只采纳最后一次发出的响应', async () => {
  const pending = []
  const p = usePagedList({
    fetcher: (params) => new Promise((resolve) => pending.push({ params, resolve })),
    immediate: false,
  })
  const first = p.search()
  const second = p.handlePageChange(3)
  assertEqual(p.loading.value, true, '请求中 loading 应为 true')

  pending[1].resolve({ data: { list: ['page3'], total: 30 } })
  await second
  assertEqual(p.list.value, ['page3'], '应展示第 3 页数据')
  assertEqual(p.loading.value, false, '最后一次响应后 loading 应复位')

  pending[0].resolve({ data: { list: ['page1'], total: 10 } })
  await first
  assertEqual(p.list.value, ['page3'], '迟到响应不得覆盖列表')
  assertEqual(p.total.value, 30, '迟到响应不得覆盖总数')
})

await check('异常上抛且 loading 复位、列表保留上次结果', async () => {
  let shouldFail = false
  const p = usePagedList({
    fetcher: async () => {
      if (shouldFail) throw new Error('boom')
      return { data: { list: ['ok'], total: 1 } }
    },
    immediate: false,
  })
  await p.fetch()
  shouldFail = true
  let caught = null
  try {
    await p.fetch()
  } catch (e) {
    caught = e
  }
  assert(caught && caught.message === 'boom', '异常应向上抛出')
  assertEqual(p.loading.value, false, '异常后 loading 必须复位')
  assertEqual(p.list.value, ['ok'], '失败不应清空已有列表')
})

await check('immediate 首屏失败不产生未捕获异常', async () => {
  let unhandled = 0
  const onUnhandled = () => {
    unhandled += 1
  }
  process.on('unhandledRejection', onUnhandled)
  usePagedList({
    fetcher: async () => {
      throw new Error('first-load-failed')
    },
    immediate: true,
  })
  await new Promise((r) => setTimeout(r, 50))
  process.off('unhandledRejection', onUnhandled)
  assertEqual(unhandled, 0, '自动首屏加载不得产生未捕获的 Promise 异常')
})

await check('漏传 fetcher 立即抛错', async () => {
  let threw = false
  try {
    usePagedList({})
  } catch (e) {
    threw = true
  }
  assert(threw, '缺少 fetcher 时必须立即抛错')
})

// ---------- 已改造页面的接入与行数 ----------

const PAGES = [
  { file: 'frontend/src/views/system/user/index.vue', baseline: 149 },
  { file: 'frontend/src/views/system/log/index.vue', baseline: 56 },
]

for (const page of PAGES) {
  await check(`页面已接入：${page.file}`, () => {
    const full = path.join(ROOT, page.file)
    const src = fs.readFileSync(full, 'utf8')
    assert(src.includes('usePagedList('), '必须使用 usePagedList')
    assert(src.includes('<SearchCard'), '必须使用 SearchCard')
    assert(!src.includes('fetchList('), '不得保留自写的 fetchList')
    assert(!/function\s+handlePageChange/.test(src), '不得保留自写的 handlePageChange')
    assert(!src.includes('loading.value = true'), '不得手工维护 loading')

    const m = src.match(/<script setup>([\s\S]*?)<\/script>/)
    assert(m, '找不到 script setup 块')
    const lines = m[1].split('\n').length
    console.log(`      脚本行数：改造前 ${page.baseline} → 改造后 ${lines}`)
    assert(lines <= page.baseline, `脚本行数不得增加（基线 ${page.baseline}，当前 ${lines}）`)
  })
}

if (failures) {
  console.error(`\n列表引擎校验未通过：${failures} 个用例失败`)
  process.exitCode = 1
} else {
  console.log('\n列表引擎校验通过')
}
