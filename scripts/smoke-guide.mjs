#!/usr/bin/env node
// 引导内容表校验：一条命令证明「flows 里写的 route/target/permission 都真实存在」。
//
// 用法：node scripts/smoke-guide.mjs（或 make smoke-guide）
//
// 检查项：
//   1. GUIDE_VERSION 是数字、GUIDE_FLOWS 非空、流程 key 唯一
//   2. 步骤的 route 能映射到真实页面文件
//   3. 步骤的 target 在该页面文件里以 data-tour 存在
//   4. 同一页面里 data-tour 不重复（key 必须在页面内唯一）
//   5. 流程/步骤的 permission 已在后端权限表登记
//
// route -> 页面文件默认按菜单分组约定推导（/system/user -> src/views/system/user/index.vue）。
// 约定外的路由 MUST 在下方 ROUTE_FILE_OVERRIDES 显式登记——不做启发式猜测，映射不到即报错。
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

const SCRIPTS_DIR = path.dirname(fileURLToPath(import.meta.url))
const ROOT = path.resolve(SCRIPTS_DIR, '..')
const FRONTEND = path.join(ROOT, 'frontend')

// 约定外路由 -> 相对 frontend/ 的页面文件。目前基座所有页面都符合约定，留空即全部走约定。
const ROUTE_FILE_OVERRIDES = {}

const PLACEMENTS = new Set(['top', 'bottom', 'left', 'right'])

const errors = []
const warnings = []

function fail(msg) {
  errors.push(msg)
}

function readFile(p) {
  return fs.readFileSync(p, 'utf8')
}

// routerComponentMap 从 router/index.js 按出现顺序配对 path 与 component，
// 作为约定推导失败时的回退（不做嵌套拼接，只按末段 path 命中）。
function routerComponentMap() {
  const file = path.join(FRONTEND, 'src/router/index.js')
  if (!fs.existsSync(file)) return {}
  const src = readFile(file)
  const re = /path:\s*'([^']*)'|component:\s*\(\)\s*=>\s*import\('@\/([^']+)'\)/g
  const map = {}
  let pending = ''
  for (const m of src.matchAll(re)) {
    if (m[1] !== undefined) {
      pending = m[1]
    } else if (m[2] !== undefined && pending) {
      map[pending] = m[2]
    }
  }
  return map
}

function resolvePageFile(route) {
  if (ROUTE_FILE_OVERRIDES[route]) {
    const p = path.join(FRONTEND, ROUTE_FILE_OVERRIDES[route])
    return fs.existsSync(p) ? p : null
  }
  const rel = route.replace(/^\//, '')
  const candidates = [`src/views/${rel}/index.vue`, `src/views/${rel}.vue`]
  for (const c of candidates) {
    const p = path.join(FRONTEND, c)
    if (fs.existsSync(p)) return p
  }
  const base = rel.split('/').pop()
  const map = routerComponentMap()
  if (map[base]) {
    const p = path.join(FRONTEND, map[base])
    if (fs.existsSync(p)) return p
  }
  return null
}

// anchorsIn 返回页面文件里所有 data-tour 的 key（重复项也会保留，供查重）。
function anchorsIn(file) {
  const src = readFile(file)
  const keys = []
  for (const m of src.matchAll(/data-tour="([^"]+)"/g)) keys.push(m[1])
  for (const m of src.matchAll(/data-tour='([^']+)'/g)) keys.push(m[1])
  return keys
}

// permissionRegistry 后端权限表：权限声明块 + router.go 的 PermissionRequired 并集。
function permissionRegistry() {
  const codes = new Set()
  const routerFile = path.join(ROOT, 'backend/router/router.go')
  if (fs.existsSync(routerFile)) {
    for (const m of readFile(routerFile).matchAll(/PermissionRequired\("([^"]+)"\)/g)) codes.add(m[1])
  }
  const dbFile = path.join(ROOT, 'backend/database/database.go')
  if (fs.existsSync(dbFile)) {
    for (const m of readFile(dbFile).matchAll(/Code:\s*"([^"]+)"/g)) codes.add(m[1])
  }
  return codes
}

async function main() {
  const flowsFile = path.join(FRONTEND, 'src/guide/flows.js')
  if (!fs.existsSync(flowsFile)) {
    fail(`找不到内容表：${path.relative(ROOT, flowsFile)}`)
    return
  }

  const mod = await import(pathToFileURL(flowsFile).href)
  const { GUIDE_VERSION, GUIDE_FLOWS } = mod

  if (typeof GUIDE_VERSION !== 'number' || Number.isNaN(GUIDE_VERSION)) {
    fail('GUIDE_VERSION 必须是数字（版本 +1 才能让已看过状态整体失效）')
  }
  if (!Array.isArray(GUIDE_FLOWS) || GUIDE_FLOWS.length === 0) {
    fail('GUIDE_FLOWS 必须是非空数组')
    return
  }

  const perms = permissionRegistry()
  const seenFlowKeys = new Set()
  const anchorsByFile = new Map()

  for (const flow of GUIDE_FLOWS) {
    const where = `流程 ${flow.key || '(无 key)'}`
    if (!flow.key) fail(`${where}: 缺少 key`)
    if (flow.key && seenFlowKeys.has(flow.key)) fail(`${where}: key 重复`)
    if (flow.key) seenFlowKeys.add(flow.key)
    if (!flow.title) fail(`${where}: 缺少 title`)
    if (!Array.isArray(flow.steps) || flow.steps.length === 0) {
      fail(`${where}: steps 不能为空`)
      continue
    }

    const checkPerm = (code, label) => {
      if (!code) return
      const codes = Array.isArray(code) ? code : [code]
      for (const c of codes) {
        if (!perms.has(c)) fail(`${where} ${label}: 权限码 "${c}" 未在后端权限表登记`)
      }
    }
    checkPerm(flow.permission, '流程级')

    for (const [i, step] of flow.steps.entries()) {
      const label = `第 ${i + 1} 步`
      if (!step.route) fail(`${where} ${label}: 缺少 route`)
      if (!step.target) fail(`${where} ${label}: 缺少 target`)
      if (!step.title) fail(`${where} ${label}: 缺少 title`)
      if (!step.desc) fail(`${where} ${label}: 缺少 desc`)
      if (!PLACEMENTS.has(step.placement)) {
        fail(`${where} ${label}: placement 必须是 top/bottom/left/right，当前为 "${step.placement}"`)
      }
      checkPerm(step.permission, label)

      if (!step.route || !step.target) continue
      const pageFile = resolvePageFile(step.route)
      if (!pageFile) {
        fail(`${where} ${label}: route "${step.route}" 映射不到页面文件（约定外路由请登记 ROUTE_FILE_OVERRIDES）`)
        continue
      }
      if (!anchorsByFile.has(pageFile)) anchorsByFile.set(pageFile, anchorsIn(pageFile))
      const anchors = anchorsByFile.get(pageFile)
      if (!anchors.includes(step.target)) {
        fail(
          `${where} ${label}: target "${step.target}" 不在 ${path.relative(ROOT, pageFile)} 里（缺 data-tour="${step.target}"）`
        )
      }
    }
  }

  for (const [file, anchors] of anchorsByFile) {
    const dup = anchors.filter((k, i) => anchors.indexOf(k) !== i)
    for (const k of new Set(dup)) {
      warnings.push(`${path.relative(ROOT, file)}: data-tour="${k}" 重复，引擎只会命中第一个`)
    }
  }

  for (const w of warnings) console.warn(`警告  ${w}`)
  if (errors.length) {
    for (const e of errors) console.error(`失败  ${e}`)
    console.error(`\n引导内容表校验未通过：${errors.length} 个问题`)
    process.exitCode = 1
    return
  }
  console.log(
    `引导内容表校验通过：${GUIDE_FLOWS.length} 条流程、${GUIDE_FLOWS.reduce((n, f) => n + f.steps.length, 0)} 个步骤（version ${GUIDE_VERSION}）`
  )
}

main().catch((e) => {
  console.error(e)
  process.exitCode = 1
})
