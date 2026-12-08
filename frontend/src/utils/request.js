import axios from 'axios'
import { ElMessage, ElMessageBox } from 'element-plus'
import router from '@/router'
import { createRequest } from '@/shared/request'

// PC 端只做两件事：把 axios 归一成 { status, data, headers }，把 Element Plus 的
// 提示/弹窗注入工厂。带 token、业务码判定、401/403、skipGlobalError 全部在
// packages/shared/src/request.js 里，三端共用同一实现（见 shared-sync 护栏）。
//
// skipGlobalError：调用方可在请求 config 上带此标记，声明「本请求的错误由我自己
// 呈现」。工厂据此跳过一切全局提示（toast、「登录已过期」弹窗、清 token）。
// 典型用途是登录页：错误要在表单内联展示。

const http = axios.create({ timeout: 30000 })

// validateStatus 恒真：4xx/5xx 也 resolve，状态码判定统一交给共享工厂，
// 避免 axios（reject）与工厂（判定）两套口径。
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
  onError: (msg) => ElMessage.error(msg),
  onUnauthorized: () =>
    new Promise((resolve) => {
      localStorage.removeItem('token')
      localStorage.removeItem('userInfo')
      localStorage.removeItem('permissions')
      ElMessageBox.confirm('登录已过期，请重新登录', '提示', {
        confirmButtonText: '重新登录',
        cancelButtonText: '取消',
        type: 'warning',
      })
        .then(() => router.push('/login'))
        .catch(() => router.push('/login'))
        .finally(resolve)
    }),
})

export default request
