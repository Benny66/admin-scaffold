import axios from 'axios'
import { showToast, showConfirmDialog } from 'vant'
import router from '@/router'
import { createRequest } from '@/shared/request'

// H5 端与 PC 端同构：仅注入 axios 传输与 vant 提示，其余逻辑来自
// packages/shared/src/request.js（三端共用，禁止在此另实现一份）。
//
// skipGlobalError：调用方声明自行呈现错误（如登录页内联展示），工厂会跳过
// toast、跳登录与清 token。

const http = axios.create({ timeout: 30000 })

async function send({ url, method, data, params, headers, responseType }) {
  const res = await http.request({
    url,
    method,
    data,
    params,
    headers,
    responseType,
    validateStatus: () => true,
  })
  return { status: res.status, data: res.data, headers: res.headers }
}

const request = createRequest({
  baseURL: '/api',
  getToken: () => localStorage.getItem('token'),
  send,
  onError: (msg) => showToast(msg),
  onUnauthorized: () =>
    new Promise((resolve) => {
      localStorage.removeItem('token')
      localStorage.removeItem('userInfo')
      showConfirmDialog({
        title: '提示',
        message: '登录已过期，请重新登录',
      })
        .then(() => router.push('/login'))
        .catch(() => router.push('/login'))
        .finally(resolve)
    }),
})

export default request
