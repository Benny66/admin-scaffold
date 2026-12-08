#!/usr/bin/env node
// 开发服务器「首访不得整页刷新」校验。
//
// 背景：Element Plus 已由 main.js 全量注册，若 vite.config.js 再挂
// unplugin-vue-components 的 ElementPlusResolver，解析器会在转换阶段注入
// `element-plus/es/components/<x>/style/css` 这类源码里不存在的深层导入。
// Vite 启动扫描看不到它们，等用户第一次点进某个菜单才发现新依赖 →
// `new dependencies optimized` → `optimized dependencies changed. reloading`
// → 整页刷新（用户反馈的「点没点过的菜单会刷一下」）。
//
// 因此这里做两层校验：
//   一、静态：配置里不得再出现按需解析器，AutoImport 不得带 resolvers；
//   二、运行时：以 --force 冷启动 dev，逐个首次请求各视图模块，
//      服务端日志不得出现依赖重优化 / reloading。
import fs from 'node:fs'
import path from 'node:path'
import { spawn } from 'node:child_process'
import { fileURLToPath } from 'node:url'

const SCRIPTS_DIR = path.dirname(fileURLToPath(import.meta.url))
const ROOT = path.resolve(SCRIPTS_DIR, '..')
const FRONTEND = path.join(ROOT, 'frontend')
const PORT = Number(process.env.SMOKE_VITE_PORT || 5199)
const BASE = `http://localhost:${PORT}`

// 与 router 的叶子页面保持一致：这些是最可能「第一次被点开」的视图
const VIEW_MODULES = [
  'src/views/system/dept/index.vue',
  'src/views/system/user/index.vue',
  'src/views/system/role/index.vue',
  'src/views/system/permission/index.vue',
  'src/views/system/dict/index.vue',
  'src/views/system/log/index.vue',
]

let failures = 0
function check(name, fn) {
  try {
    fn()
    console.log(`通过  ${name}`)
  } catch (e) {
    failures += 1
    console.error(`失败  ${name}\n      ${e && e.message ? e.message : e}`)
  }
}
function assert(cond, msg) {
  if (!cond) throw new Error(msg)
}

const readCode = (p) =>
  fs
    .readFileSync(p, 'utf8')
    .split('\n')
    .filter((line) => !/^\s*\/\//.test(line))
    .join('\n')

// ---------- 一、静态契约 ----------
check('vite.config.js 未挂 Element Plus 按需解析器', () => {
  const code = readCode(path.join(FRONTEND, 'vite.config.js'))
  assert(!/ElementPlusResolver/.test(code), '仍出现 ElementPlusResolver')
  assert(!/\bComponents\s*\(/.test(code), '仍调用 Components(...)')
})

check('AutoImport 不带 resolvers，只自动导入框架 API', () => {
  const code = readCode(path.join(FRONTEND, 'vite.config.js'))
  assert(!/resolvers\s*:/.test(code), 'AutoImport 仍配置了 resolvers')
  const block = code.match(/AutoImport\s*\(\s*{([\s\S]*?)}\s*\)/)
  assert(block, '找不到 AutoImport 配置块')
  assert(/imports\s*:\s*\[[^\]]*'vue'/.test(block[1]), 'AutoImport 未保留 vue')
})

// ---------- 二、冷启动运行时 ----------
function waitForReady(child, timeoutMs = 60000) {
  return new Promise((resolve, reject) => {
    let out = ''
    const timer = setTimeout(() => reject(new Error('dev 服务器 60s 未就绪')), timeoutMs)
    const onData = (buf) => {
      out += buf.toString()
      if (/ready in/.test(out)) {
        clearTimeout(timer)
        resolve()
      }
    }
    child.stdout.on('data', onData)
    child.stderr.on('data', onData)
    child.on('exit', (code) => {
      clearTimeout(timer)
      reject(new Error(`dev 服务器提前退出，code=${code}\n${out.slice(0, 800)}`))
    })
  })
}

async function main() {
  // 必须从「真·空白缓存」起步：--force 只是重打包已记录的依赖清单，
  // 上一轮记录的深层样式依赖会被沿用，从而掩盖「首访才发现新依赖」的问题。
  fs.rmSync(path.join(FRONTEND, 'node_modules/.vite'), { recursive: true, force: true })

  const child = spawn('npx', ['vite', '--port', String(PORT), '--strictPort'], {
    cwd: FRONTEND,
    env: { ...process.env, VITE_API_BASE: 'http://127.0.0.1:1' },
    stdio: ['ignore', 'pipe', 'pipe'],
  })
  let log = ''
  child.stdout.on('data', (b) => (log += b.toString()))
  child.stderr.on('data', (b) => (log += b.toString()))

  const hits = []
  try {
    await waitForReady(child)
    // 先拿入口，再逐个「第一次」请求视图模块，模拟用户点菜单
    for (const url of ['/', '/src/main.js', '/src/router/index.js', ...VIEW_MODULES.map((m) => '/' + m)]) {
      const res = await fetch(BASE + url)
      const body = await res.text()
      hits.push({ url, status: res.status, bytes: body.length })
    }
    // 留一点时间让 vite 把重优化日志刷出来
    await new Promise((r) => setTimeout(r, 1500))
  } finally {
    child.kill('SIGTERM')
    await new Promise((r) => setTimeout(r, 500))
    if (!child.killed) child.kill('SIGKILL')
  }

  check(`冷启动后首访 ${VIEW_MODULES.length} 个视图模块，服务端未触发依赖重优化`, () => {
    const bad = log.match(/.*(new dependencies optimized|optimized dependencies changed|reloading).*/gi)
    assert(!bad, `日志出现重优化：\n      ${(bad || []).slice(0, 5).join('\n      ')}`)
  })

  // 上面这条日志有时在纯 HTTP 请求下不打印，但「首访才发现新依赖」一定会
  // 反映到预构建清单里：出现 element-plus/es/components/* 这类深层条目，
  // 就等于浏览器进入该页面时收到了 full-reload 信号。
  check('预构建清单里没有首访才被发现的 Element Plus 深层依赖', () => {
    const metaPath = path.join(FRONTEND, 'node_modules/.vite/deps/_metadata.json')
    assert(fs.existsSync(metaPath), `找不到预构建清单：${metaPath}`)
    const meta = JSON.parse(fs.readFileSync(metaPath, 'utf8'))
    const deep = Object.keys(meta.optimized || {}).filter((k) => /element-plus\/es\/components\//.test(k))
    assert(!deep.length, `清单出现深层依赖（会导致整页刷新）：\n      ${deep.slice(0, 5).join('\n      ')}`)
  })

  check('首访视图模块均返回 200 且为已编译 JS', () => {
    // 入口 '/' 是 index.html（几百字节），只校验 JS 模块的体积
    const failed = hits.filter((h) => h.url !== '/' && (h.status !== 200 || h.bytes < 1000))
    assert(!failed.length, `异常响应：${JSON.stringify(failed)}`)
  })

  if (failures) {
    const logPath = '/tmp/workbuddy-fix-vite-dep-reload-smoke.log'
    fs.writeFileSync(logPath, log + '\n\n' + JSON.stringify(hits, null, 2))
    console.error(`\n失败 ${failures} 项，vite 原始日志：${logPath}`)
    process.exit(1)
  }
  console.log('\n全部通过')
}

main().catch((e) => {
  console.error(`失败  运行崩溃\n      ${e && e.message ? e.message : e}`)
  process.exit(1)
})
