#!/usr/bin/env node
// 移动端工作台静态契约护栏。
//
// 移动端的「加完业务就有人能用」全靠一条配置链：
//   config/workbench.js 登记 → router 有真实路由 → 页面文件真实存在 → Home 渲染三个组件
// 任何一环断了，表现都是「功能做完了但工作台上看不见 / 点进去 404」，且构建不会报错。
// 这个脚本把四环变成可断言：跑 `make smoke-mobile` 即知链条是否完整。
//
// 断言清单：
//   1. Home.vue 用到了 StatCards / QuickActions（三段式不能被改回欢迎页）
//   2. App.vue 按 meta.tabbar 挂 AppTabBar（底部导航不挂在页面里）
//   3. workbench.js 的每条 quickActions.to 在 router 中存在，且对应页面文件真实存在
//   4. workbench.js / router 里的 permission 必须是后端 database.go 里存在的权限码
//   5. 流程页（有 permission 的页）不得标 tabbar: true（避免中途误触丢表单）
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const SCRIPTS_DIR = path.dirname(fileURLToPath(import.meta.url))
const ROOT = path.resolve(SCRIPTS_DIR, '..')
const MOBILE_SRC = path.join(ROOT, 'mobile/src')

const HOME = path.join(MOBILE_SRC, 'views/Home.vue')
const APP = path.join(MOBILE_SRC, 'App.vue')
const CONFIG = path.join(MOBILE_SRC, 'config/workbench.js')
const ROUTER = path.join(MOBILE_SRC, 'router/index.js')
const DB_SEED = path.join(ROOT, 'backend/database/database.go')

let failures = 0
function check(cond, okMsg, failMsg) {
  if (cond) {
    console.log(`通过  ${okMsg}`)
  } else {
    failures += 1
    console.error(`失败  ${failMsg}`)
  }
}

function read(file) {
  if (!fs.existsSync(file)) {
    failures += 1
    console.error(`失败  缺少文件 ${path.relative(ROOT, file)}`)
    return ''
  }
  // 去掉整行注释，避免「注释里写了规范」被误判成已实现
  return fs
    .readFileSync(file, 'utf8')
    .split('\n')
    .filter((l) => !/^\s*(\/\/|\/\*|\*)/.test(l))
    .join('\n')
}

const homeCode = read(HOME)
const appCode = read(APP)
const configCode = read(CONFIG)
const routerCode = read(ROUTER)
const seedCode = fs.existsSync(DB_SEED) ? fs.readFileSync(DB_SEED, 'utf8') : ''

// ---- 1. 三段式：Home 必须渲染指标卡与快捷操作 ----
check(
  /<StatCards[\s>]/.test(homeCode) && /<QuickActions[\s>]/.test(homeCode),
  'Home.vue 渲染了 StatCards + QuickActions（工作台三段式完整）',
  'Home.vue 缺少 <StatCards> 或 <QuickActions>：登录落地页必须含今日统计与快捷操作'
)

// ---- 2. 底部导航由 App.vue 统一挂载 ----
check(
  /<AppTabBar[\s>]/.test(appCode) && /meta\.tabbar/.test(appCode),
  'App.vue 按 route.meta.tabbar 挂载 AppTabBar',
  'App.vue 未按 meta.tabbar 挂载 AppTabBar（底部导航不会出现）'
)

// ---- 解析 router：path → 组件文件 ----
// 只认对象字面量里的 path / component / meta，够用且不引第三方解析器
const routeEntries = []
const routeBlocks = routerCode.split(/\n\s*\{\n/).slice(1)
for (const block of routeBlocks) {
  const pathMatch = block.match(/path:\s*'([^']+)'/)
  if (!pathMatch) continue
  const importMatch = block.match(/import\(\s*'@\/([^']+)'\s*\)/)
  const permMatch = block.match(/permission:\s*'([^']+)'/)
  const tabbarMatch = /tabbar:\s*true/.test(block)
  routeEntries.push({
    path: pathMatch[1],
    file: importMatch ? importMatch[1] : null,
    permission: permMatch ? permMatch[1] : '',
    tabbar: tabbarMatch,
  })
}

check(routeEntries.length > 0, `解析到 ${routeEntries.length} 条路由`, '未能从 router/index.js 解析出任何路由')

// 懒加载指向的页面文件必须存在（拼错 import 路径构建期不报，运行期才白屏）
const missingPages = routeEntries.filter((r) => r.file && !fs.existsSync(path.join(MOBILE_SRC, r.file)))
check(
  missingPages.length === 0,
  '所有路由的懒加载页面文件均存在',
  `以下路由指向的页面不存在：${missingPages.map((r) => `${r.path} → ${r.file}`).join('，')}`
)

// ---- 3. quickActions 的 to 必须落在真实路由上 ----
const actionTo = [...configCode.matchAll(/to:\s*'([^']+)'/g)].map((m) => m[1])
check(actionTo.length > 0, `登记了 ${actionTo.length} 个快捷操作入口`, 'config/workbench.js 没有任何 quickActions.to')

const routePaths = new Set(routeEntries.map((r) => r.path))
const orphanTo = actionTo.filter((to) => !routePaths.has(to))
check(
  orphanTo.length === 0,
  '所有快捷操作 to 均已注册路由',
  `快捷操作指向了不存在的路由（点进去 404）：${orphanTo.join('，')}`
)

// ---- 4. 权限码必须与后端种子一致 ----
const seedCodes = new Set([...seedCode.matchAll(/Code:\s*"([^"]+)"/g)].map((m) => m[1]))
const configPerms = [...configCode.matchAll(/permission:\s*'([^']+)'/g)].map((m) => m[1])
const routerPerms = routeEntries.map((r) => r.permission).filter(Boolean)
const badPerms = [...new Set([...configPerms, ...routerPerms])].filter((p) => !seedCodes.has(p))
check(
  badPerms.length === 0,
  '工作台与路由使用的权限码均存在于后端种子',
  `以下权限码后端不存在（入口会永远被隐藏或无需权限却藏起来）：${badPerms.join('，')}`
)

// ---- 5. 流程页不得挂底部导航 ----
const flowWithTabbar = routeEntries.filter((r) => r.permission && r.tabbar)
check(
  flowWithTabbar.length === 0,
  '流程页均未挂 tabbar（中途不会误触丢表单）',
  `以下流程页错误地标了 tabbar: true：${flowWithTabbar.map((r) => r.path).join('，')}`
)

// ---- 6. 主操作唯一 ----
const primaryCount = (configCode.match(/primary:\s*true/g) || []).length
check(primaryCount <= 1, '主操作（primary）不超过 1 个', `主操作有 ${primaryCount} 个，工作台只允许一个高亮主操作`)

if (failures) {
  console.error(`\n失败 ${failures} 项`)
  process.exit(1)
}
console.log('\n全部通过')
