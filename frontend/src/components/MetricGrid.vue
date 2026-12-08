<script setup>
// 指标卡网格：报表页只传数据，不关心栅格、占位态与色调。
//
// items 每项：{ label, value, unit?, hint?, tone? }
// tone: default | success | warning | danger | info（只改数值颜色，不改布局）
// 空数组 / 全部 value 为 null 时显示「暂不可用」，而不是渲染一排空卡片。
import { computed } from 'vue'

const props = defineProps({
  items: { type: Array, default: () => [] },
  cols: { type: Number, default: 4 },
  loading: { type: Boolean, default: false },
})

const TONES = ['default', 'success', 'warning', 'danger', 'info']

const usable = computed(() => (props.items || []).filter((it) => it && it.label))

// 所有值都缺失 = 数据源不可用，给占位态；有任意一项有值就正常渲染（缺的项显示 --）
const allMissing = computed(
  () => usable.value.length > 0 && usable.value.every((it) => it.value === null || it.value === undefined || it.value === ''),
)

const gridStyle = computed(() => ({ '--metric-cols': String(Math.max(1, Number(props.cols) || 4)) }))

function toneClass(tone) {
  return `metric--${TONES.includes(tone) ? tone : 'default'}`
}

function displayValue(it) {
  if (it.value === null || it.value === undefined || it.value === '') return '--'
  return it.value
}
</script>

<template>
  <div v-loading="loading" class="metric-grid" :style="gridStyle" data-testid="metric-grid">
    <el-empty v-if="!usable.length || allMissing" :image-size="72" description="暂不可用" />
    <template v-else>
      <div v-for="(it, i) in usable" :key="it.label + i" class="metric" :class="toneClass(it.tone)">
        <p class="metric__label">{{ it.label }}</p>
        <p class="metric__value">
          <span class="metric__num">{{ displayValue(it) }}</span>
          <span v-if="it.unit" class="metric__unit">{{ it.unit }}</span>
        </p>
        <p v-if="it.hint" class="metric__hint">{{ it.hint }}</p>
      </div>
    </template>
  </div>
</template>

<style scoped>
.metric-grid {
  display: grid;
  grid-template-columns: repeat(var(--metric-cols, 4), minmax(0, 1fr));
  gap: 12px;
}
@media (max-width: 900px) {
  .metric-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 520px) {
  .metric-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
.metric {
  padding: 16px;
  border: 1px solid var(--el-border-color-lighter, #ebeef5);
  border-radius: 8px;
  background: var(--el-bg-color, #fff);
}
.metric__label {
  margin: 0 0 8px;
  font-size: 13px;
  color: var(--el-text-color-secondary, #909399);
}
.metric__value {
  margin: 0;
  display: flex;
  align-items: baseline;
  gap: 4px;
}
.metric__num {
  font-size: 24px;
  font-weight: 600;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
}
.metric__unit {
  font-size: 12px;
  color: var(--el-text-color-secondary, #909399);
}
.metric__hint {
  margin: 8px 0 0;
  font-size: 12px;
  color: var(--el-text-color-secondary, #909399);
}
.metric--success .metric__num {
  color: var(--el-color-success, #67c23a);
}
.metric--warning .metric__num {
  color: var(--el-color-warning, #e6a23c);
}
.metric--danger .metric__num {
  color: var(--el-color-danger, #f56c6c);
}
.metric--info .metric__num {
  color: var(--el-color-info, #909399);
}
</style>
