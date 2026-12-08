<template>
  <router-view />
  <!-- 引导渲染层：全站只挂这一次，页面通过 data-tour 声明锚点即可被引导（见 guide/flows.js） -->
  <GuideTour />
</template>

<script setup>
import GuideTour from '@/guide/GuideTour.vue'
</script>
