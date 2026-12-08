// usePagedList：列表页「查询条件 + 分页 + loading + 重置」的统一实现。
//
// 空值约定：''、null、undefined、0 默认不参与请求（业务里 0 常代表「未选择」）；
// 需要显式传 0 时用 omitEmpty: false 关闭。
//
// 异常约定：fetcher 抛错时 fetch() 原样 reject（错误提示交给统一拦截器），
// 但 loading 一定复位；immediate 自动首屏加载内部吞掉 rejection，避免未捕获异常。
//
// 竞态约定：并发请求只采纳最后一次发出的响应（见 design D3）。
import { reactive, ref } from 'vue'

const EMPTY_VALUES = new Set(['', null, undefined, 0])

function isEmpty(v) {
  return EMPTY_VALUES.has(v)
}

export function usePagedList(options = {}) {
  const {
    fetcher,
    query: queryProto = {},
    pageSize: initialPageSize = 10,
    immediate = true,
    omitEmpty = true,
    pageKey = 'page',
    pageSizeKey = 'page_size',
  } = options

  if (typeof fetcher !== 'function') {
    throw new Error('usePagedList: options.fetcher 必须是函数')
  }

  // 原型深拷贝一层即可：条件值都是标量或数组，业务不会在原型里放对象引用做可变状态
  const proto = { ...queryProto }

  const list = ref([])
  const total = ref(0)
  const loading = ref(false)
  const page = ref(1)
  const pageSize = ref(initialPageSize)
  const query = reactive({ ...proto })

  let seq = 0

  // buildParams 每次发送时拼装：query 保持干净，分页键不污染查询条件对象
  function buildParams() {
    const params = {}
    for (const [k, v] of Object.entries(query)) {
      if (omitEmpty && isEmpty(v)) continue
      params[k] = v
    }
    params[pageKey] = page.value
    params[pageSizeKey] = pageSize.value
    return params
  }

  async function fetch() {
    const current = ++seq
    loading.value = true
    try {
      const res = await fetcher(buildParams())
      // 迟到的响应直接丢弃：不改数据，也不关掉更新请求的 loading
      if (current !== seq) return
      // 兼容 { data: { list, total } }（基座统一响应）与 { list, total } 两种形状
      const payload = res && res.data !== undefined ? res.data : res
      list.value = (payload && payload.list) || []
      total.value = (payload && payload.total) || 0
    } finally {
      if (current === seq) loading.value = false
    }
  }

  // search 回到第 1 页再查（改条件后停在原页会看到空列表）
  function search() {
    page.value = 1
    return fetch()
  }

  // reset 把条件还原成原型：原型里没有的键一并移除，避免残留过滤条件
  function reset() {
    for (const k of Object.keys(query)) {
      if (!(k in proto)) delete query[k]
    }
    Object.assign(query, proto)
    page.value = 1
    return fetch()
  }

  function handlePageChange(p) {
    page.value = p
    return fetch()
  }

  function handleSizeChange(s) {
    pageSize.value = s
    page.value = 1
    return fetch()
  }

  if (immediate) {
    // 自动首屏加载：调用方没有 catch 机会，内部吞掉 rejection（异常提示由拦截器负责）
    fetch().catch(() => {})
  }

  return {
    list,
    total,
    loading,
    query,
    page,
    pageSize,
    fetch,
    search,
    reset,
    handlePageChange,
    handleSizeChange,
  }
}
