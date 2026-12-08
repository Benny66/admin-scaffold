#!/usr/bin/env node
// 移动端函数式提示组件的样式护栏。
//
// 移动端用 unplugin-vue-components + VantResolver 按需引入，它只会给「模板里出现
// 的 <van-*>」注入样式。showToast / showConfirmDialog 是 JS 直接调用，模板里没有
// 标签，样式必须由入口 main.js 显式引入——漏一行就会渲染成裸文字（401 过期弹窗
// 没遮罩、没卡片、按钮没样式）。这个脚本把「用到哪个函数式 API 就必须引入哪个
// style」变成可断言的静态契约。
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const SCRIPTS_DIR = path.dirname(fileURLToPath(import.meta.url))
const ROOT = path.resolve(SCRIPTS_DIR, '..')
const MOBILE_SRC = path.join(ROOT, 'mobile/src')

// 函数式 API → 需要的样式入口（vant 4 的 style 入口自带 overlay/popup/button 等依赖）
const FUNC_API_STYLE = [
  { api: /\bshowToast\b|\bshowSuccessToast\b|\bshowFailToast\b|\bshowLoadingToast\b/, style: 'vant/es/toast/style', name: 'toast' },
  { api: /\bshowConfirmDialog\b|\bshowDialog\b/, style: 'vant/es/dialog/style', name: 'dialog' },
  { api: /\bshowNotify\b/, style: 'vant/es/notify/style', name: 'notify' },
  { api: /\bshowImagePreview\b/, style: 'vant/es/image-preview/style', name: 'image-preview' },
]

let failures = 0
function assert(cond, msg) {
  if (!cond) throw new Error(msg)
}

function walk(dir) {
  return fs.readdirSync(dir, { withFileTypes: true }).flatMap((d) => {
    const p = path.join(dir, d.name)
    return d.isDirectory() ? walk(p) : [p]
  })
}

const files = walk(MOBILE_SRC).filter((f) => /\.(vue|js)$/.test(f))
const mainCode = fs
  .readFileSync(path.join(MOBILE_SRC, 'main.js'), 'utf8')
  .split('\n')
  .filter((line) => !/^\s*\/\//.test(line))
  .join('\n')

const used = new Set()
for (const f of files) {
  const code = fs
    .readFileSync(f, 'utf8')
    .split('\n')
    .filter((line) => !/^\s*\/\//.test(line))
    .join('\n')
  for (const entry of FUNC_API_STYLE) {
    if (entry.api.test(code)) used.add(entry.name)
  }
}

console.log(`扫描 ${files.length} 个文件，用到的函数式提示组件：${[...used].join(', ') || '无'}`)

for (const entry of FUNC_API_STYLE) {
  if (!used.has(entry.name)) continue
  const ok = mainCode.includes(`'${entry.style}'`) || mainCode.includes(`"${entry.style}"`)
  if (ok) {
    console.log(`通过  ${entry.name} 的样式已在 mobile/src/main.js 引入`)
  } else {
    failures += 1
    console.error(`失败  用到 ${entry.name} 却未引入 '${entry.style}'（弹窗/toast 会没有样式）`)
  }
}

// 反向：不许用全量 CSS 兜底（会让按需引入失效、体积翻倍）
if (/vant\/lib\/index\.css/.test(mainCode)) {
  failures += 1
  console.error('失败  mobile/src/main.js 引入了 vant 全量样式（vant/lib/index.css），请按需引入')
}

if (failures) {
  console.error(`\n失败 ${failures} 项`)
  process.exit(1)
}
console.log('\n全部通过')
