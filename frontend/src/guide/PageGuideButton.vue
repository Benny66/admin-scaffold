<template>
  <el-dropdown v-if="flows.length" trigger="click" @command="handleCommand">
    <el-button text class="guide-btn">
      <el-icon><QuestionFilled /></el-icon>
      <span>重看引导</span>
    </el-button>
    <template #dropdown>
      <el-dropdown-menu>
        <el-dropdown-item v-for="f in flows" :key="f.key" :command="f.key">
          <div class="guide-item">
            <div class="guide-item-title">{{ f.title }}</div>
            <div class="guide-item-desc">{{ f.desc }}</div>
          </div>
        </el-dropdown-item>
      </el-dropdown-menu>
    </template>
  </el-dropdown>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { GUIDE_FLOWS } from './flows'
import { canAccess, useGuide } from './useGuide'

const route = useRoute()
const app = useAppStore()
const { start } = useGuide()

// 只列出「当前路由至少有一个可执行步骤」且流程级权限通过的流程；
// 一条都没有时不渲染按钮，避免出现点开为空的入口（spec「当前页无可用流程」）
const flows = computed(() =>
  GUIDE_FLOWS.filter(
    (f) =>
      canAccess(app, f.permission) &&
      f.steps.some((s) => s.route === route.path && canAccess(app, s.permission))
  )
)

function handleCommand(key) {
  start(key)
}
</script>

<style scoped>
.guide-btn {
  color: #a6adb4;
}

.guide-btn:hover {
  color: #fff;
}

.guide-item {
  padding: 4px 0;
}

.guide-item-title {
  font-size: 13px;
  color: #303133;
}

.guide-item-desc {
  font-size: 12px;
  color: #909399;
  max-width: 260px;
  white-space: normal;
  line-height: 1.5;
}
</style>
