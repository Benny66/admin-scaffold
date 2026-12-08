// AUTO-GENERATED FILE. DO NOT EDIT.
// source: packages/shared/src/request.js
// sha256: c9a8c0143bf8482125a0bba4561f10551e1306c4cfc193492f7cbc1f71f653cd

// 请求工厂：把「带 token、业务码判定、401/403 处理、skipGlobalError」这套逻辑
// 写一次，三端只注入各自的传输层与 UI 适配器。
//
// 三端差异只在两个回调里：
//   send         —— PC/H5 用 axios，小程序用 uni.request；必须归一成
//                   Promise<{ status, data, headers }>，不得在 4xx 时 reject。
//   onUnauthorized / onError —— PC 注入 Element Message，H5 注入 vant Toast，
//                   小程序注入 uni.showToast。
//
// 返回的实例同时提供 get/post/put/del 与 delete 别名（delete 是保留字，
// 老代码沿用 request.delete 的写法，不做强改）。

export function createRequest(options = {}) {
  const {
    baseURL = '/api',
    getToken = () => '',
    send,
    onUnauthorized = () => {},
    onError = () => {},
    onSuccess,
  } = options

  if (typeof send !== 'function') {
    throw new Error('createRequest: options.send 必须是函数')
  }

  // 401 并发时只弹一次「登录已过期」，否则五个并发请求会叠五个弹窗
  let unauthorizedShowing = false

  function resolveURL(url) {
    if (/^https?:\/\//.test(url)) return url
    return baseURL + url
  }

  async function request(config = {}) {
    const skip = !!config.skipGlobalError
    const headers = { ...(config.headers || {}) }
    const token = getToken()
    if (token) headers.Authorization = `Bearer ${token}`

    let res
    try {
      res = await send({
        url: resolveURL(config.url),
        method: (config.method || 'GET').toUpperCase(),
        params: config.params,
        data: config.data,
        headers,
        responseType: config.responseType,
      })
    } catch (e) {
      const msg = '网络连接失败，请检查网络'
      if (!skip) onError(msg)
      throw new Error(msg)
    }

    const status = res.status
    const body = res.data

    // 401：会话过期。skipGlobalError 时由调用方内联展示（登录页「密码错误」）
    if (status === 401) {
      if (skip) {
        throw new Error((body && body.message) || '用户名或密码错误')
      }
      if (!unauthorizedShowing) {
        unauthorizedShowing = true
        Promise.resolve(onUnauthorized()).finally(() => {
          unauthorizedShowing = false
        })
      }
      throw new Error('登录已过期')
    }

    if (status === 403) {
      const msg = '没有权限执行此操作'
      if (!skip) onError(msg)
      throw new Error(msg)
    }

    if (status < 200 || status >= 300) {
      const msg = (body && body.message) || `请求错误 (${status})`
      if (!skip) onError(msg)
      throw new Error(msg)
    }

    // 文件流：返回 { data, headers }，调用方自行取 content-disposition 与 Blob。
    // 服务端用 JSON 报错时（HTTP 200 + code != 200）body 不是 Blob，按业务错误处理，
    // 避免把一段错误 JSON 当文件下载下来。
    if (config.responseType === 'blob') {
      if (typeof Blob !== 'undefined' && body instanceof Blob) {
        return { data: body, headers: res.headers || {} }
      }
      const msg = (body && body.message) || '请求失败'
      if (!skip) onError(msg)
      throw new Error(msg)
    }

    if (body && body.code === 200) {
      if (onSuccess) onSuccess(body)
      return body
    }

    const msg = (body && body.message) || '请求失败'
    if (!skip) onError(msg)
    throw new Error(msg)
  }

  const get = (url, config = {}) => request({ ...config, url, method: 'GET' })
  const post = (url, data, config = {}) => request({ ...config, url, method: 'POST', data })
  const put = (url, data, config = {}) => request({ ...config, url, method: 'PUT', data })
  const del = (url, config = {}) => request({ ...config, url, method: 'DELETE' })

  return { request, get, post, put, del, delete: del }
}
