<template>
  <router-view />
  <!-- 底部导航只出现在 meta.tabbar 的一级页面；登录/新增/列表页自动隐藏 -->
  <AppTabBar v-if="showTabBar" />
</template>

<script setup>
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import AppTabBar from '@/components/AppTabBar.vue'
import { useAppStore } from '@/stores/app'

const route = useRoute()
const showTabBar = computed(() => !!route.meta.tabbar)
const appStore = useAppStore()

// 品牌信息（系统名/logo/favicon/主题色）在 App 级统一拉一次。
// 移动端没有 PC 的 Layout 容器，业务页（列表/新增/我的）不经过 Home，
// 若只在 Login/Home 里请求，这些页面刷新后主题变量为空、按钮退回 Vant 默认蓝，
// 表现为「首页是品牌色、点进去按钮又变了」。
onMounted(() => {
  appStore.fetchSystemInfo()
})
</script>
