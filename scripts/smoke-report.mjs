#!/usr/bin/env node
// 报表展示件的静态契约校验：MetricGrid / ChartBox。
//
// 这两个组件没有业务页消费（基座不带报表），无法用「跑一个页面」证明行为，
// 因此把「必须有的实现细节」变成可断言的静态契约：
//   - 空态 / 加载态 / 占位文案存在
//   - ChartBox 必须监听容器尺寸变化并在卸载时销毁实例
//   - echarts 只允许在 ChartBox 里 import（避免每个报表页各引一份，打包体积失控）
//   - echarts 必须在 deps.yaml 登记（依赖登记制）
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const SCRIPTS_DIR = path.dirname(fileURLToPath(import.meta.url))
const ROOT = path.resolve(SCRIPTS_DIR, '..')
const FRONTEND_SRC = path.join(ROOT, 'frontend/src')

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

const read = (p) => fs.readFileSync(p, 'utf8')

// 结构断言必须忽略整行注释，否则「把代码注释掉」也能骗过检查（负例实测踩过）
const readCode = (p) =>
  read(p)
    .split('\n')
    .filter((line) => !/^\s*\/\//.test(line))
    .join('\n')

const metricPath = path.join(FRONTEND_SRC, 'components/MetricGrid.vue')
const chartPath = path.join(FRONTEND_SRC, 'components/ChartBox.vue')

check('MetricGrid：存在且声明 items/cols/loading', () => {
  const s = read(metricPath)
  for (const p of ['items', 'cols', 'loading']) {
    assert(new RegExp(`\\b${p}:\\s*\\{`).test(s), `缺少 prop "${p}"`)
  }
})

check('MetricGrid：空数据与全空值都落到「暂不可用」占位态', () => {
  const s = read(metricPath)
  assert(s.includes('暂不可用'), '缺少「暂不可用」占位文案')
  assert(/allMissing/.test(s), '缺少「全部值为空」的判定')
  assert(/v-if="!usable\.length \|\| allMissing"/.test(s), '占位态条件必须同时覆盖空数组与全空值')
})

check('MetricGrid：tone 只认白名单，非法值回落 default', () => {
  const s = readCode(metricPath)
  assert(/const TONES = \[/.test(s), 'tone 应有白名单常量')
  assert(/TONES\.includes\(tone\) \? tone : 'default'/.test(s), '非法 tone 必须回落 default')
})

check('ChartBox：声明 option/height/loading/empty', () => {
  const s = read(chartPath)
  for (const p of ['option', 'height', 'loading', 'empty']) {
    assert(new RegExp(`\\b${p}:\\s*\\{`).test(s), `缺少 prop "${p}"`)
  }
})

check('ChartBox：监听容器尺寸（ResizeObserver）+ window.resize 兜底', () => {
  const s = readCode(chartPath)
  assert(/new ResizeObserver\(/.test(s), '必须有 ResizeObserver')
  assert(/observer\.observe\(/.test(s), '必须 observe 容器')
  assert(/addEventListener\('resize'/.test(s), '必须有 window.resize 兜底')
  assert(/removeEventListener\('resize'/.test(s), '卸载时必须移除 resize 监听')
})

check('ChartBox：卸载销毁实例，切换指标不叠加旧 series', () => {
  const s = readCode(chartPath)
  assert(/onBeforeUnmount\(/.test(s), '必须注册卸载钩子')
  assert(/chart\.dispose\(\)/.test(s), '卸载时必须 dispose')
  assert(/setOption\(props\.option, true\)/.test(s), 'setOption 必须 notMerge=true')
})

check('ChartBox：空态与加载态都在模板里生效', () => {
  const s = readCode(chartPath)
  assert(/v-loading="loading"/.test(s), '缺少加载态')
  assert(/chart-box__empty/.test(s), '缺少空态容器')
})

check('echarts 只允许 ChartBox 引用', () => {
  const offenders = []
  const walk = (dir) => {
    for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
      const full = path.join(dir, entry.name)
      if (entry.isDirectory()) {
        walk(full)
        continue
      }
      if (!/\.(vue|js)$/.test(entry.name)) continue
      if (full === chartPath) continue
      if (/from ['"]echarts['"]|require\(['"]echarts['"]\)/.test(read(full))) offenders.push(path.relative(ROOT, full))
    }
  }
  walk(FRONTEND_SRC)
  assert(offenders.length === 0, `以下文件直接引用了 echarts（应改用 <ChartBox>）：${offenders.join(', ')}`)
})

check('echarts 已在 deps.yaml 登记且真实存在于 frontend/package.json', () => {
  const deps = read(path.join(ROOT, 'deps.yaml'))
  const pkg = JSON.parse(read(path.join(ROOT, 'frontend/package.json')))
  const block = deps.split('\nfrontend:')[1]
  assert(block, 'deps.yaml 缺少 frontend 段')
  assert(/- package: echarts\b/.test(block), 'deps.yaml 未登记 echarts')
  assert(pkg.dependencies && pkg.dependencies.echarts, 'frontend/package.json 的 dependencies 缺少 echarts')
})

if (failures) {
  console.error(`\n报表展示件校验未通过：${failures} 个用例失败`)
  process.exitCode = 1
} else {
  console.log('\n报表展示件校验通过')
}
