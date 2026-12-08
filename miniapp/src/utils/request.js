// miniapp 端 HTTP 请求封装层（基于 uni.request，不引 axios）
//
// 多端铁律落地（miniapp-wechat-end spec 的「HTTP 请求必须走封装层」要求）：
//   - 所有业务请求 MUST 走本封装，eslint flat config 用 no-restricted-syntax
//     抓 CallExpression[callee.object.name='uni'][callee.property.name='request']
//     强制禁止直接调用 uni.request（本文件是唯一豁免）。
//   - 行为（token、401、403、业务码、skipGlobalError）由 packages/shared/src/request.js
//     统一实现，本文件只注入 uni 传输与 uni 提示——三端不再各写一份拦截器。
//
// 不接 refresh 链路（design D10）：等 in-progress 的 auth-token-lifecycle 归档后
// 再开 follow-up change 把 miniapp 接入令牌版本吊销 + 刷新令牌 + 静默续期。
import { createRequest } from '@/shared/request'

const BASE_URL = (import.meta.env.VITE_API_BASE || 'http://localhost:8080') + '/api'

// send 把 uni.request 归一成 { status, data, headers }（不 reject 4xx/5xx，
// 状态码判定在共享工厂里）。GET 的 params 交给 uni 拼 query。
function send({ url, method, data, params, headers }) {
  return new Promise((resolve, reject) => {
    // 注意：本行是 uni.request 的唯一合法调用点（eslint 豁免）
    uni.request({
      url,
      method,
      data: method === 'GET' ? params : data,
      header: headers,
      success: (res) => {
        resolve({ status: res.statusCode, data: res.data, headers: res.header || {} })
      },
      fail: () => {
        reject(new Error('network'))
      },
    })
  })
}

const request = createRequest({
  baseURL: BASE_URL,
  getToken: () => uni.getStorageSync('token'),
  send,
  onError: (msg) => uni.showToast({ title: msg, icon: 'none' }),
  onUnauthorized: () =>
    new Promise((resolve) => {
      uni.removeStorageSync('token')
      uni.removeStorageSync('userInfo')
      uni.showModal({
        title: '提示',
        content: '登录已过期，请重新登录',
        showCancel: false,
        complete: () => {
          uni.reLaunch({ url: '/pages/login/index' })
          resolve()
        },
      })
    }),
})

// request.get/post/put/del 由工厂提供；delete 是兼容 axios 写法的别名
export default request
