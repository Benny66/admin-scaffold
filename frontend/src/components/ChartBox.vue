<script setup>
// ECharts 容器：只负责「容器尺寸 / 主题 / 空态 / 加载态 / 销毁」。
//
// 业务页只给 option：<ChartBox :option="option" :loading="loading" />
// ResizeObserver 覆盖「侧栏折叠、抽屉打开、父容器 display 变化」这类 window.resize
// 抓不到的场景，window.resize 作为兜底（老浏览器没有 ResizeObserver 时）。
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as echarts from 'echarts'

const props = defineProps({
  option: { type: Object, default: null },
  height: { type: String, default: '320px' },
  loading: { type: Boolean, default: false },
  empty: { type: Boolean, default: false },
  emptyText: { type: String, default: '暂无数据' },
})

const el = ref(null)
let chart = null
let observer = null

function hasOption(o) {
  if (!o || typeof o !== 'object') return false
  const series = o.series
  if (Array.isArray(series)) return series.length > 0
  return Boolean(o.xAxis || o.yAxis || o.dataset)
}

function render() {
  if (!chart || !props.option) return
  // notMerge=true：切换指标时残留的旧 series 必须被清掉，否则会叠图
  chart.setOption(props.option, true)
}

function resize() {
  if (chart) chart.resize()
}

function ensureChart() {
  if (chart || !el.value) return
  chart = echarts.init(el.value)
  render()
}

function destroy() {
  if (observer) {
    observer.disconnect()
    observer = null
  }
  if (chart) {
    chart.dispose()
    chart = null
  }
}

onMounted(() => {
  if (props.empty) return
  ensureChart()
  if (typeof ResizeObserver !== 'undefined' && el.value) {
    observer = new ResizeObserver(resize)
    observer.observe(el.value)
  }
  window.addEventListener('resize', resize)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', resize)
  destroy()
})

// 空态切换：从有数据变空要销毁实例（否则透明 canvas 盖在占位文案上）
watch(
  () => props.empty,
  (isEmpty) => {
    if (isEmpty) {
      destroy()
      return
    }
    ensureChart()
  },
)

watch(
  () => props.option,
  () => {
    if (props.empty) return
    ensureChart()
    render()
  },
  { deep: true },
)
</script>

<template>
  <div v-loading="loading" class="chart-box" data-testid="chart-box">
    <div v-if="empty || (!hasOption(option) && !loading)" class="chart-box__empty">
      <slot name="empty">
        <el-empty :image-size="64" :description="emptyText" />
      </slot>
    </div>
    <div v-show="!empty" ref="el" class="chart-box__canvas" :style="{ height }" />
  </div>
</template>

<style scoped>
.chart-box {
  position: relative;
  width: 100%;
}
.chart-box__canvas {
  width: 100%;
}
.chart-box__empty {
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
