<template>
  <!-- 工作台「今日统计」：2 列宫格，数值 + 单位 + 标题。
       数据源由 Home.vue 注入（GET /api/dashboard/summary），这里只管展示。 -->
  <div class="stat-grid">
    <div v-for="item in items" :key="item.key" class="stat-cell">
      <div class="stat-value">
        <span class="num">{{ item.value === null || item.value === undefined ? '—' : item.value }}</span>
        <span v-if="item.unit" class="unit">{{ item.unit }}</span>
      </div>
      <div class="stat-title">
        <van-icon v-if="item.icon" :name="item.icon" class="stat-icon" />
        {{ item.title }}
      </div>
    </div>
  </div>
</template>

<script setup>
// 纯展示组件：不做取数、不做权限过滤（谁该看到哪张卡由 Home 决定），
// 这样报表页、业务详情页也能直接复用同一套卡片排版。
defineProps({
  // [{ key, title, value, unit, icon }]
  items: { type: Array, default: () => [] },
})
</script>

<style scoped>
.stat-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px;
  padding: 0 16px 16px;
}
.stat-cell {
  background: #fff;
  border-radius: 12px;
  padding: 14px 16px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.04);
}
.stat-value {
  display: flex;
  align-items: baseline;
  gap: 4px;
}
.num {
  font-size: 24px;
  font-weight: 600;
  color: #323233;
  line-height: 1.2;
}
.unit {
  font-size: 12px;
  color: #969799;
}
.stat-title {
  margin-top: 6px;
  font-size: 12px;
  color: #969799;
  display: flex;
  align-items: center;
  gap: 4px;
}
.stat-icon {
  font-size: 13px;
}
</style>
