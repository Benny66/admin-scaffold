import { defineStore } from 'pinia'
import { getSystemInfo } from '@/api'
import {
  applyThemeVars,
  applyDefaultTheme,
  deriveThemeVars,
  extractDominantColor,
} from '@/utils/colorExtract'

// BRAND_CACHE_VERSION 缓存结构版本。deriveThemeVars 的输出结构或算法变化时 +1，
// 让老缓存整体失效——design D5 只覆盖了「换 logo 自动失效」，管不到基座升级后
// 旧缓存把旧算法算出的色值钉死在本地。
//
// v2：变量族新增 --van-blue / --van-primary-color（fix-theme-consistency）。
// 不升版的话，老用户命中 v1 缓存只会注入 EP 变量，Vant 按钮继续是默认蓝，
// 表现为「升级了但移动端没变」。
const BRAND_CACHE_VERSION = 'v2'

// brandCacheKey 把 logo URL 编进缓存 key：换 logo 文件名即自动失效重算（design D5）。
function brandCacheKey(logoUrl) {
  return `brand_theme_${BRAND_CACHE_VERSION}_${logoUrl}`
}

// readBrandCache / writeBrandCache：无痕模式下 localStorage 读写会直接抛错，
// 故统一 try-catch 静默降级——缓存不可用只影响「少算一次」，不影响主题注入。
function readBrandCache(key) {
  try {
    const raw = localStorage.getItem(key)
    return raw ? JSON.parse(raw) : null
  } catch (e) {
    return null
  }
}

function writeBrandCache(key, vars) {
  try {
    localStorage.setItem(key, JSON.stringify(vars))
  } catch (e) {
    // 配额满或存储被禁用：放弃缓存，下次重新提取
  }
}

export const useAppStore = defineStore('app', {
  state: () => ({
    userInfo: JSON.parse(localStorage.getItem('userInfo') || 'null'),
    permissions: JSON.parse(localStorage.getItem('permissions') || '[]'),
    systemName: localStorage.getItem('systemName') || '',
    subtitle: localStorage.getItem('subtitle') || '',
    logo: localStorage.getItem('logo') || '',
    footer: localStorage.getItem('footer') || '',
    loginBg: localStorage.getItem('loginBg') || '',
    loginBgMobile: localStorage.getItem('loginBgMobile') || '',
    // 演示模式标识（后端 demo.enabled）。前端不据此隐藏按钮——口径是「保留按钮、
    // 点击由服务端 423 提示」，这里只用于标识与埋点，见 AGENTS.md 第 7 节。
    demoMode: localStorage.getItem('demoMode') === '1',
    // logo 加载失败标记（如 config 配了但 backend/static 下文件不存在）。
    // 刻意不持久化：补上文件后刷新即可恢复，无需清缓存。
    logoFailed: false,
  }),
  getters: {
    isLoggedIn: (state) => !!state.userInfo && !!localStorage.getItem('token'),
    isAdmin: (state) => !!state.userInfo?.is_admin,
    // 所有 logo 展示点共用同一个判断，避免每个组件各存一份失败状态
    logoAvailable: (state) => !!state.logo && !state.logoFailed,
  },
  actions: {
    setUserInfo(userInfo) {
      this.userInfo = userInfo
      localStorage.setItem('userInfo', JSON.stringify(userInfo))
    },
    setPermissions(permissions) {
      this.permissions = permissions
      localStorage.setItem('permissions', JSON.stringify(permissions))
    },
    setSystemName(name) {
      this.systemName = name
      localStorage.setItem('systemName', name)
    },
    setSubtitle(subtitle) {
      this.subtitle = subtitle
      localStorage.setItem('subtitle', subtitle)
    },
    setLogo(logo) {
      this.logo = logo
      localStorage.setItem('logo', logo)
    },
    setFooter(footer) {
      this.footer = footer
      localStorage.setItem('footer', footer)
    },
    setLoginBg(loginBg) {
      this.loginBg = loginBg
      localStorage.setItem('loginBg', loginBg)
    },
    setLoginBgMobile(loginBgMobile) {
      this.loginBgMobile = loginBgMobile
      localStorage.setItem('loginBgMobile', loginBgMobile)
    },
    setDemoMode(on) {
      this.demoMode = !!on
      localStorage.setItem('demoMode', this.demoMode ? '1' : '0')
    },
    // 任一展示点加载失败即标记，其余展示点随之回退到文字，不再产生破图
    markLogoFailed() {
      this.logoFailed = true
    },
    hasPermission(code) {
      if (this.isAdmin) return true
      return this.permissions.includes(code)
    },
    // applyBrandTheme 从 logo 提取主色并注入全站主题变量（brand-color-extract spec）。
    // 任一环节失败（无 logo / 加载失败 / 纯灰或透明）都注入统一默认主题，
    // 保证 PC 与移动端在同一默认色上，不再各退各的 fallback。
    async applyBrandTheme(logoUrl) {
      // 整条链路兜底：本 action 被 fetchSystemInfo 以「即发即忘」方式调用（不 await，
      // 免得图片加载拖慢品牌信息渲染），故必须自己吞掉所有异常——否则会产生
      // unhandled rejection，且主题变量停在半注入状态。
      try {
        // 无 logo：注入统一默认主题（applyDefaultTheme），而不是清空变量。
        // 清空会让两端退回各自的 CSS fallback，出现 EP #409eff / Vant #1989fa /
        // 渐变 #1f6feb 三个蓝并存（fix-theme-consistency）。
        if (!logoUrl) {
          applyDefaultTheme()
          return
        }

        // 命中缓存：直接注入，不重复做 Canvas 提取
        const cacheKey = brandCacheKey(logoUrl)
        const cached = readBrandCache(cacheKey)
        if (cached) {
          applyThemeVars(cached)
          return
        }

        const primary = await extractDominantColor(logoUrl)
        // 提取失败（纯灰 / 全透明 / 加载失败）与无 logo 同路径回退
        if (!primary) {
          applyDefaultTheme()
          return
        }

        const vars = deriveThemeVars(primary)
        applyThemeVars(vars)
        writeBrandCache(cacheKey, vars)
      } catch (e) {
        applyDefaultTheme()
      }
    },
    async fetchSystemInfo() {
      try {
        const res = await getSystemInfo()
        if (res.code === 200 && res.data) {
          const { name, subtitle, logo, favicon, footer, login_bg, login_bg_mobile, demo_mode } = res.data
          this.setSystemName(name || 'Base Admin')
          this.setSubtitle(subtitle || '')
          this.setLogo(logo || '')
          this.setFooter(footer || '')
          this.setLoginBg(login_bg || '')
          this.setLoginBgMobile(login_bg_mobile || '')
          this.setDemoMode(demo_mode)
          // 品牌色派生必须在拿到 logo 之后：无 logo / 提取失败都回退默认蓝色
          this.applyBrandTheme(logo || '')
          // 运行时动态设置浏览器标签图标（favicon 跟随 config，而非编译期写死）
          if (favicon) {
            let link = document.querySelector('link[rel="icon"]')
            if (!link) {
              link = document.createElement('link')
              link.rel = 'icon'
              document.head.appendChild(link)
            }
            link.href = favicon
          }
        }
      } catch (e) {
        // 静默失败，使用默认值
      }
    },
    logout() {
      this.userInfo = null
      this.permissions = []
      localStorage.removeItem('token')
      localStorage.removeItem('userInfo')
      localStorage.removeItem('permissions')
    },
  },
})
