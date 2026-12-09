<template>
  <router-view />
  <!-- 底部导航只出现在 meta.tabbar 的一级页面；登录/新增/列表页自动隐藏 -->
  <AppTabBar v-if="showTabBar" />
</template>

<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import AppTabBar from '@/components/AppTabBar.vue'

const route = useRoute()
const showTabBar = computed(() => !!route.meta.tabbar)
</script>
