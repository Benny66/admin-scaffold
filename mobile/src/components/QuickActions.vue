<template>
  <!-- 工作台「快捷操作」：把开单 / 新增 / 办理这类动作放在首屏正中间，
       用户点一下就能进到对应的新增页，而不是先去翻导航。
       配置来源：mobile/src/config/workbench.js 的 quickActions（唯一登记点）。 -->
  <div class="quick-actions">
    <div v-for="item in actions" :key="item.key" class="action-item" @click="$emit('action', item)">
      <div class="action-icon" :class="{ primary: item.primary }">
        <van-icon :name="item.icon || 'plus'" />
      </div>
      <div class="action-title">{{ item.title }}</div>
    </div>
    <div v-if="!actions.length" class="action-empty">暂无可用的快捷操作</div>
  </div>
</template>

<script setup>
// 只负责排版与点击上抛，跳转交给页面（那里能统一处理权限兜底、返回刷新等）。
defineProps({
  actions: { type: Array, default: () => [] },
})

defineEmits(['action'])
</script>

<style scoped>
.quick-actions {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px 8px;
  padding: 16px;
  background: #fff;
  border-radius: 12px;
  margin: 0 16px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.04);
}
.action-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  cursor: pointer;
}
.action-icon {
  width: 48px;
  height: 48px;
  line-height: 48px;
  text-align: center;
  border-radius: 14px;
  font-size: 22px;
  /* 主色只走主题变量：品牌色从 logo 提取后这里必须跟着变，
     写死 #1989fa 会出现「渐变是品牌色、宫格还是 Vant 蓝」的割裂。 */
  color: var(--van-primary-color, #1989fa);
  background: var(--el-color-primary-light-9, #ecf5ff);
}
/* 主操作（开单 / 新增）：实心色块，视觉上一眼能抓住 */
.action-icon.primary {
  color: #fff;
  background: var(--van-primary-color, #1989fa);
}
.action-title {
  font-size: 12px;
  color: #323233;
  text-align: center;
  line-height: 1.3;
}
.action-empty {
  grid-column: 1 / -1;
  text-align: center;
  color: #969799;
  font-size: 12px;
  padding: 8px 0;
}
</style>
