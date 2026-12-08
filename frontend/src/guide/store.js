// 引导的运行时状态：模块级单例（与 Pinia 无关，见 design D2）。
// GuideTour / PageGuideButton / useGuide 读写同一份 reactive，页面不需要注入任何东西。
import { reactive } from 'vue'

export const guideState = reactive({
  active: false,
  flowKey: '',
  flow: null,
  // 过滤后的步骤（已剔除无权限与锚点不存在的步骤），进度分母以它为准
  steps: [],
  index: 0,
  // 当前目标在视口中的矩形（fixed 定位坐标系）
  rect: null,
  placement: 'bottom',
})

// memorySeen 存储不可用时的退化位置（隐私模式 / 配额满）。仅本次会话有效。
// 结构：storageKey -> Set<flowKey>
const memorySeen = new Map()

function storageKey(userId, version) {
  // userId 进 key：同一台机器多账号互不干扰（spec「多账号互不干扰」）
  return `guide_seen_${userId || 'anon'}_v${version}`
}

function readPersisted(key) {
  try {
    const raw = localStorage.getItem(key)
    const arr = raw ? JSON.parse(raw) : []
    return Array.isArray(arr) ? arr : []
  } catch (e) {
    return []
  }
}

// readSeen 读取已看过的流程 key 数组；持久化与内存标记取并集，任何失败都不抛错。
export function readSeen(userId, version) {
  const key = storageKey(userId, version)
  const persisted = readPersisted(key)
  const mem = memorySeen.get(key)
  if (!mem || mem.size === 0) return persisted
  return Array.from(new Set([...persisted, ...mem]))
}

// markSeen 记录一条流程已看过。写入失败时退化为内存标记，调用方无感知。
export function markSeen(userId, version, flowKey) {
  const key = storageKey(userId, version)
  const seen = readSeen(userId, version)
  if (seen.includes(flowKey)) return
  seen.push(flowKey)
  try {
    localStorage.setItem(key, JSON.stringify(seen))
  } catch (e) {
    // 隐私模式 / 配额满：退化为内存标记（spec「隐私模式写入失败」）
    const mem = memorySeen.get(key) || new Set()
    mem.add(flowKey)
    memorySeen.set(key, mem)
  }
}
