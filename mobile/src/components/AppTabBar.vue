<template>
  <!-- 底部导航：只在 router meta.tabbar 为真的页面出现（工作台 / 我的），
       登录页、新增页这类流程页不显示，避免中途误触跳走丢表单。 -->
  <van-tabbar route safe-area-inset-bottom>
    <van-tabbar-item v-for="item in tabs" :key="item.path" :to="item.path" :icon="item.icon">
      {{ item.title }}
    </van-tabbar-item>
  </van-tabbar>
</template>

<script setup>
import { computed } from 'vue'
import { useAppStore } from '@/stores/app'

// tab 顺序即底部顺序。tabbar 只放一级页面：业务页（列表/新增）不进 tabbar，
// 它们的入口走工作台快捷操作，避免 tab 越加越多。
const appStore = useAppStore()

const allTabs = [
  { path: '/', title: '工作台', icon: 'wap-home-o' },
  { path: '/mine', title: '我的', icon: 'user-o' },
]

// 预留 permission 字段：将来若某个 tab 需要权限（如「报表」），填权限码即可自动隐藏
const tabs = computed(() => allTabs.filter((t) => appStore.hasPermission(t.permission)))
</script>
