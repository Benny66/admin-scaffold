import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'

// Vant 的函数式组件不经过模板标签，VantResolver 只会给模板里出现的 <van-*> 注入样式，
// 所以这里必须手动引入，否则：
//   - showToast 的提示变成裸文字
//   - 401 过期弹窗没有遮罩、没有白色卡片、按钮全无样式（「登录已过期」只剩几行字）
// 新增函数式 API（showNotify / showImagePreview / showDialog 等）时对应补一行 style。
import 'vant/es/toast/style'
import 'vant/es/dialog/style'
import './assets/styles/global.css'

const app = createApp(App)
const pinia = createPinia()

app.use(pinia)
app.use(router)
app.mount('#app')
