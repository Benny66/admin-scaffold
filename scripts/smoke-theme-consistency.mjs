#!/usr/bin/env node
// 主题一致性静态护栏（fix-theme-consistency）。
//
// 背景：同一个品牌主色在项目里曾被三处各写一遍——Element Plus 默认 #409eff、
// 两端登录页 fallback #1f6feb / #1989fa、Vant 默认 #1989fa。品牌色提取成功后，
// 又因为只派生 EP 变量，移动端出现「渐变跟着品牌色、按钮还是 Vant 蓝」。
//
// 这个脚本把「主色只有一个真相」变成可断言的静态契约：
//   1. 两端业务样式里，主色 hex 只允许出现在 var(--x, #hex) 的 fallback 位置
//   2. deriveThemeVars 必须派生 Vant 变量（--van-blue / --van-primary-color）
//   3. 两端 colorExtract.js 必须逐字节一致（与 Go guard 双保险，便于本地快速发现）
//   4. stores/app.js 不得再退回 clearThemeVars（回退语义已统一为注入默认主题）
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const SCRIPTS_DIR = path.dirname(fileURLToPath(import.meta.url))
const ROOT = path.resolve(SCRIPTS_DIR, '..')

// 主色清单：任何一处裸写都算违规。新增品牌相关色值时先想清楚是否该进主题变量。
// #001529 是侧边栏原来的固定深色，现改为 --brand-to 派生，旧值一出现就是回退。
const BRAND_HEXES = ['#1989fa', '#409eff', '#3f6ef5', '#1f6feb', '#0d3b8c', '#ecf5ff', '#001529']

const SCAN_ROOTS = [
  path.join(ROOT, 'frontend/src'),
  path.join(ROOT, 'mobile/src'),
]
const EXTS = new Set(['.vue', '.css'])

let failures = 0
function fail(msg) {
  failures += 1
  console.error(`失败  ${msg}`)
}
function ok(msg) {
  console.log(`通过  ${msg}`)
}

function walk(dir) {
  return fs.readdirSync(dir, { withFileTypes: true }).flatMap((d) => {
    const p = path.join(dir, d.name)
    return d.isDirectory() ? walk(p) : [p]
  })
}

// ---- 1. 主色硬编码 ----
const hexRe = new RegExp(`(${BRAND_HEXES.map((h) => h.replace('#', '#')).join('|')})`, 'i')
let scanned = 0
const violations = []

for (const rootDir of SCAN_ROOTS) {
  if (!fs.existsSync(rootDir)) continue
  for (const file of walk(rootDir).filter((f) => EXTS.has(path.extname(f)))) {
    scanned += 1
    const lines = fs.readFileSync(file, 'utf8').split('\n')
    // 块注释跨行状态：CSS 注释的续行常常不带 *，只按行首前缀判断会误报
    let inComment = false
    lines.forEach((line, i) => {
      let code = line

      if (inComment) {
        const end = code.indexOf('*/')
        if (end === -1) return
        code = code.slice(end + 2)
        inComment = false
      }
      // 行内完整块注释
      code = code.replace(/\/\*.*?\*\//g, '')
      const start = code.indexOf('/*')
      if (start !== -1) {
        code = code.slice(0, start)
        inComment = true
      }
      // 行尾 // 注释（极少见，防御一下）
      const lineComment = code.indexOf('//')
      if (lineComment !== -1) code = code.slice(0, lineComment)

      if (!hexRe.test(code)) return
      // 带 fallback 的变量引用是允许的唯一形态
      if (code.includes('var(--')) return
      violations.push(`${path.relative(ROOT, file)}:${i + 1}  ${line.trim()}`)
    })
  }
}

if (violations.length) {
  fail(`发现 ${violations.length} 处裸写主色（应改成 var(--变量, fallback)）:\n  ${violations.join('\n  ')}`)
} else {
  ok(`扫描 ${scanned} 个样式文件，无裸写主色`)
}

// ---- 2. Vant 变量已派生 ----
const colorExtractPath = path.join(ROOT, 'frontend/src/utils/colorExtract.js')
const extractCode = fs.readFileSync(colorExtractPath, 'utf8')
for (const v of ["'--van-blue'", "'--van-primary-color'"]) {
  if (extractCode.includes(v)) ok(`deriveThemeVars 派生 ${v}`)
  else fail(`deriveThemeVars 未派生 ${v}：Vant 组件会停在默认蓝`)
}
if (/export function applyDefaultTheme/.test(extractCode)) ok('提供 applyDefaultTheme（无品牌色时注入统一默认主题）')
else fail('缺少 applyDefaultTheme：回退路径会退回各端 fallback，出现多个蓝')

// ---- 3. 两端实现一致 ----
const mobileExtractPath = path.join(ROOT, 'mobile/src/utils/colorExtract.js')
if (fs.readFileSync(colorExtractPath, 'utf8') === fs.readFileSync(mobileExtractPath, 'utf8')) {
  ok('两端 colorExtract.js 逐字节一致')
} else {
  fail('两端 colorExtract.js 不一致（guard 测试也会失败），请同步另一份')
}

// ---- 4. store 不再用 clearThemeVars 做回退 ----
for (const rel of ['frontend/src/stores/app.js', 'mobile/src/stores/app.js']) {
  const code = fs.readFileSync(path.join(ROOT, rel), 'utf8')
  if (/\bclearThemeVars\(\)/.test(code)) {
    fail(`${rel} 仍在调用 clearThemeVars()：回退必须用 applyDefaultTheme()`)
  } else {
    ok(`${rel} 回退使用 applyDefaultTheme`)
  }
}

// ---- 5. 侧边栏底色跟随品牌深色阶 ----
// 侧边栏是唯一不经过 bg-color 变量的深色区域，最容易在下一次改版里被写回死黑。
const layoutPath = path.join(ROOT, 'frontend/src/layout/Layout.vue')
const layoutCode = fs.readFileSync(layoutPath, 'utf8')
if (layoutCode.includes('var(--brand-to')) {
  ok('Layout.vue 侧边栏底色使用 --brand-to')
} else {
  fail('Layout.vue 侧边栏底色未使用 --brand-to：换 logo 后侧边栏与主色脱节')
}

if (failures) {
  console.error(`\n失败 ${failures} 项`)
  process.exit(1)
}
console.log('\n全部通过')
