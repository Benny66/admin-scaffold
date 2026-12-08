<template>
  <Teleport to="body">
    <div v-if="guideState.active" class="guide-root">
      <!-- 捕获点击的透明遮罩：点任意空白 = 下一步（design D1） -->
      <div class="guide-overlay" @click="next" />

      <!-- 挖洞：目标位置元素自身用超大 box-shadow 压暗全屏，中间露出真实页面 -->
      <div class="guide-hole" :style="holeStyle" />

      <!-- 手指：指尖朝向目标，按 placement 旋转 -->
      <div class="guide-finger" :style="fingerStyle">
        <svg viewBox="0 0 24 24" width="28" height="28" fill="currentColor" aria-hidden="true">
          <path
            d="M9.2 2.4a1.6 1.6 0 0 1 3.2 0v8.4h.6V8.6a1.5 1.5 0 0 1 3 0v2.6h.6V9.9a1.5 1.5 0 0 1 3 0v7.4c0 3.1-2.3 5.3-5.4 5.3h-1.5c-1.8 0-3.2-.9-4.2-2.4l-3.4-5.1a1.6 1.6 0 0 1 2.6-1.9l1.5 1.7V2.4Z"
          />
        </svg>
      </div>

      <!-- 气泡 -->
      <div ref="bubbleRef" class="guide-bubble" :style="bubbleStyle" @click.stop>
        <div class="guide-arrow" :style="arrowStyle" />
        <div class="guide-head">
          <span class="guide-progress">{{ guideState.index + 1 }}/{{ guideState.steps.length }}</span>
          <span class="guide-title">{{ step?.title || '' }}</span>
        </div>
        <p class="guide-desc">{{ step?.desc || '' }}</p>
        <div class="guide-actions">
          <el-button text size="small" @click="skip">跳过</el-button>
          <span class="guide-spacer" />
          <el-button size="small" :disabled="guideState.index === 0" @click="prev">上一步</el-button>
          <el-button type="primary" size="small" @click="next">
            {{ isLast ? '完成' : '下一步' }}
          </el-button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { GUIDE_FLOWS, GUIDE_VERSION } from './flows'
import { guideState, readSeen } from './store'
import { canAccess, useGuide } from './useGuide'

const app = useAppStore()
const route = useRoute()
const { start, next, prev, skip, refreshRect } = useGuide()

const bubbleRef = ref(null)
const holeStyle = ref({})
const bubbleStyle = ref({})
const arrowStyle = ref({})
const fingerStyle = ref({})

const step = computed(() => guideState.steps[guideState.index] || null)
const isLast = computed(() => guideState.index + 1 >= guideState.steps.length)

const PAD = 12
const GAP = 14
const OPPOSITE = { top: 'bottom', bottom: 'top', left: 'right', right: 'left' }

// layout 两段式：先按视口收敛宽度并落位，等 DOM 按该宽度排版后再量高度算最终位置。
// 宽度先定是为了避免「先按 340px 量高、再压到 280px」导致的箭头错位。
async function layout() {
  const rect = guideState.rect
  if (!rect || !bubbleRef.value) return

  const vw = window.innerWidth
  const vh = window.innerHeight
  const width = Math.min(340, vw - PAD * 2)

  bubbleStyle.value = { ...bubbleStyle.value, width: `${width}px` }
  await nextTick()
  if (!bubbleRef.value) return
  const height = bubbleRef.value.offsetHeight

  let side = guideState.placement
  const space = {
    top: rect.top,
    bottom: vh - (rect.top + rect.height),
    left: rect.left,
    right: vw - (rect.left + rect.width),
  }
  const need = { top: height + GAP, bottom: height + GAP, left: width + GAP, right: width + GAP }
  if (space[side] < need[side] && space[OPPOSITE[side]] > space[side]) side = OPPOSITE[side]

  const cx = rect.left + rect.width / 2
  const cy = rect.top + rect.height / 2
  let left = cx - width / 2
  let top = rect.top + rect.height + GAP
  if (side === 'top') top = rect.top - GAP - height
  if (side === 'left') {
    left = rect.left - GAP - width
    top = cy - height / 2
  }
  if (side === 'right') {
    left = rect.left + rect.width + GAP
    top = cy - height / 2
  }
  left = Math.min(Math.max(left, PAD), Math.max(PAD, vw - width - PAD))
  top = Math.min(Math.max(top, PAD), Math.max(PAD, vh - height - PAD))

  let arrow
  if (side === 'top' || side === 'bottom') {
    const ax = Math.min(Math.max(cx - left, 18), width - 18)
    arrow = side === 'top' ? { left: `${ax}px`, bottom: '-6px' } : { left: `${ax}px`, top: '-6px' }
  } else {
    const ay = Math.min(Math.max(cy - top, 18), height - 18)
    arrow = side === 'left' ? { top: `${ay}px`, right: '-6px' } : { top: `${ay}px`, left: '-6px' }
  }

  let fx = cx
  let fy = cy
  let deg = 0
  if (side === 'top') {
    fy = rect.top - 8
    deg = 180
  } else if (side === 'bottom') {
    fy = rect.top + rect.height + 8
    deg = 0
  } else if (side === 'left') {
    fx = rect.left - 8
    deg = 90
  } else {
    fx = rect.left + rect.width + 8
    deg = -90
  }

  holeStyle.value = {
    left: `${rect.left - 4}px`,
    top: `${rect.top - 4}px`,
    width: `${rect.width + 8}px`,
    height: `${rect.height + 8}px`,
  }
  bubbleStyle.value = { left: `${left}px`, top: `${top}px`, width: `${width}px` }
  arrowStyle.value = arrow
  fingerStyle.value = {
    left: `${fx}px`,
    top: `${fy}px`,
    transform: `translate(-50%, -50%) rotate(${deg}deg)`,
  }
}

let rafId = 0
function scheduleRelayout() {
  if (rafId) return
  rafId = requestAnimationFrame(() => {
    rafId = 0
    refreshRect()
    layout()
  })
}

function onKeydown(e) {
  if (!guideState.active) return
  if (e.key === 'Escape') {
    e.preventDefault()
    // Esc = 主动退出，记为已看过（spec「按 Esc 退出」）
    skip()
  }
}

// ---- 自动引导：登录后 + 路由就绪 + 有权限 + 未看过，只尝试一次 ----
let autoTried = false
function tryAutoStart() {
  if (autoTried) return
  const userId = app.userInfo?.id
  if (!userId || route.path === '/login') return
  const seen = readSeen(userId, GUIDE_VERSION)
  const flow = GUIDE_FLOWS.find(
    (f) => f.auto && canAccess(app, f.permission) && !seen.includes(f.key)
  )
  if (!flow) return
  autoTried = true
  // 留一帧给页面首屏数据与布局，减少「等目标」的轮询时间
  setTimeout(() => start(flow.key), 450)
}

watch(
  () => [guideState.active, guideState.index, guideState.rect],
  async () => {
    if (!guideState.active) return
    await nextTick()
    layout()
  }
)

watch(
  () => [app.userInfo?.id, route.path],
  () => tryAutoStart(),
  { immediate: true }
)

onMounted(() => {
  window.addEventListener('keydown', onKeydown)
  window.addEventListener('resize', scheduleRelayout)
  // 捕获阶段监听：页面内部滚动容器（如表格）也能触发重算
  window.addEventListener('scroll', scheduleRelayout, true)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
  window.removeEventListener('resize', scheduleRelayout)
  window.removeEventListener('scroll', scheduleRelayout, true)
  if (rafId) cancelAnimationFrame(rafId)
})
</script>

<style scoped>
.guide-root {
  position: fixed;
  inset: 0;
  z-index: 3000;
}

.guide-overlay {
  position: absolute;
  inset: 0;
  background: transparent;
  cursor: pointer;
}

.guide-hole {
  position: absolute;
  border-radius: 8px;
  box-shadow: 0 0 0 9999px rgba(0, 0, 0, 0.55);
  outline: 2px solid var(--el-color-primary, #409eff);
  outline-offset: 2px;
  pointer-events: none;
  transition: left 0.18s ease, top 0.18s ease, width 0.18s ease, height 0.18s ease;
}

.guide-finger {
  position: absolute;
  color: var(--el-color-primary, #409eff);
  filter: drop-shadow(0 2px 4px rgba(0, 0, 0, 0.35));
  pointer-events: none;
  transition: left 0.18s ease, top 0.18s ease;
}

.guide-bubble {
  position: absolute;
  box-sizing: border-box;
  padding: 16px;
  background: #fff;
  border-radius: 10px;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.2);
  color: #303133;
  transition: left 0.18s ease, top 0.18s ease;
}

.guide-arrow {
  position: absolute;
  width: 12px;
  height: 12px;
  background: #fff;
  transform: rotate(45deg);
  box-shadow: 0 0 6px rgba(0, 0, 0, 0.06);
}

.guide-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.guide-progress {
  flex: none;
  font-size: 12px;
  color: var(--el-color-primary, #409eff);
  background: var(--el-color-primary-light-9, #ecf5ff);
  border-radius: 10px;
  padding: 1px 8px;
}

.guide-title {
  font-size: 15px;
  font-weight: 600;
  line-height: 1.4;
}

.guide-desc {
  margin: 0 0 12px;
  font-size: 13px;
  line-height: 1.7;
  color: #606266;
  word-break: break-word;
}

.guide-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.guide-spacer {
  flex: 1;
}
</style>
