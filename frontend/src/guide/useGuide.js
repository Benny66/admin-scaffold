// 引导引擎（组合式）：负责「流程筛选 → 跳路由 → 等目标 → 出步骤」，不负责画。
// 渲染在 GuideTour.vue，触发在 PageGuideButton.vue，页面代码不感知引擎存在。
import { nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { GUIDE_FLOWS, GUIDE_VERSION } from './flows'
import { guideState, markSeen } from './store'

// TARGET_TIMEOUT 等目标元素出现的上限。超时即跳过该步（design D3）。
const TARGET_TIMEOUT = 3000

// runToken 用来作废进行中的异步步骤：用户中途 Esc / 重开另一条流程时，
// 旧流程里仍在等待的 rAF 轮询必须停下来，不能再改状态。
let runToken = 0

// stepSeq 步骤序号：快速连点「下一步」会有多个 showStep 并发等待目标，
// 只有最后一次调用允许落状态，避免旧步骤迟到后把索引改回去。
let stepSeq = 0

// canAccess 权限判定：字符串或数组（任一满足），空值视为不限制。
// 与 v-permission 指令共用同一个 appStore.hasPermission，避免两套口径。
export function canAccess(app, code) {
  if (!code) return true
  const codes = Array.isArray(code) ? code : [code]
  return codes.some((c) => app.hasPermission(c))
}

function getRect(target) {
  const el = document.querySelector(`[data-tour="${target}"]`)
  if (!el) return null
  const r = el.getBoundingClientRect()
  // 隐藏元素（display:none / 权限指令已移除）宽高为 0，按「不存在」处理
  if (!r.width && !r.height) return null
  return { top: r.top, left: r.left, width: r.width, height: r.height }
}

function waitForTarget(target, timeout = TARGET_TIMEOUT) {
  return new Promise((resolve) => {
    const startedAt = performance.now()
    const tick = () => {
      const rect = getRect(target)
      if (rect) {
        resolve(rect)
        return
      }
      if (performance.now() - startedAt >= timeout) {
        resolve(null)
        return
      }
      requestAnimationFrame(tick)
    }
    tick()
  })
}

export function useGuide() {
  const router = useRouter()
  const route = useRoute()
  const app = useAppStore()

  function close() {
    runToken += 1
    guideState.active = false
    guideState.flow = null
    guideState.flowKey = ''
    guideState.steps = []
    guideState.index = 0
    guideState.rect = null
  }

  // finish = 用户主动结束（完成 / 跳过 / Esc），写「已看过」
  function finish() {
    const { flowKey, flow } = guideState
    const userId = app.userInfo?.id
    if (flowKey && flow && userId) markSeen(userId, GUIDE_VERSION, flowKey)
    close()
  }

  async function showStep(index) {
    if (!guideState.active) return
    const token = runToken
    const currentStep = ++stepSeq
    const stillCurrent = () => token === runToken && currentStep === stepSeq
    if (index >= guideState.steps.length) {
      finish()
      return
    }
    let next = index
    if (next < 0) next = 0

    const step = guideState.steps[next]

    // 跨路由步骤：先跳转，等路由与页面渲染完成后再找目标
    if (step.route && route.path !== step.route) {
      try {
        await router.push(step.route)
      } catch (e) {
        // 导航被重复点击取消时按当前页继续，不中断引导
      }
      if (!stillCurrent()) return
    }

    const rect = await waitForTarget(step.target)
    if (!stillCurrent()) return

    if (!rect) {
      // 目标不存在：删掉这一步（进度分母同步收紧）后继续下一条，
      // 绝不渲染无目标的全屏纯遮罩（spec「锚点缺失的健壮性」）
      guideState.steps.splice(next, 1)
      if (!guideState.steps.length) {
        close()
        return
      }
      if (next >= guideState.steps.length) {
        finish()
        return
      }
      await showStep(next)
      return
    }

    if (!stillCurrent()) return
    guideState.index = next
    guideState.placement = step.placement || 'bottom'
    guideState.rect = rect
  }

  async function start(key) {
    if (!app.isLoggedIn) return false
    const flow = GUIDE_FLOWS.find((f) => f.key === key)
    if (!flow || !canAccess(app, flow.permission)) return false

    const steps = flow.steps.filter((s) => canAccess(app, s.permission))
    if (!steps.length) return false

    runToken += 1
    guideState.active = true
    guideState.flow = flow
    guideState.flowKey = flow.key
    guideState.steps = steps
    guideState.index = 0
    guideState.rect = null
    guideState.placement = 'bottom'

    await nextTick()
    await showStep(0)
    return true
  }

  async function next() {
    if (!guideState.active) return
    await showStep(guideState.index + 1)
  }

  async function prev() {
    if (!guideState.active) return
    await showStep(guideState.index - 1)
  }

  // skip 与 finish 同义：跳过 = 主动结束且记为已看过
  function skip() {
    finish()
  }

  // stop 用于代码侧静默关闭，不写已看过（未完成的流程不算看过）
  function stop() {
    close()
  }

  // refreshRect 供滚动/resize 时重新取目标位置（只取位置，不重跑等待逻辑）
  function refreshRect() {
    if (!guideState.active) return
    const step = guideState.steps[guideState.index]
    if (!step) return
    const rect = getRect(step.target)
    if (rect) guideState.rect = rect
  }

  return { start, next, prev, skip, stop, refreshRect }
}
