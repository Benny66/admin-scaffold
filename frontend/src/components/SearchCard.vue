<template>
  <el-card class="search-card" shadow="never">
    <el-form inline @submit.prevent>
      <slot />
      <el-form-item>
        <el-button type="primary" :loading="loading" @click="$emit('search')">查询</el-button>
        <el-button @click="$emit('reset')">重置</el-button>
        <slot name="actions" />
      </el-form-item>
    </el-form>
  </el-card>
</template>

<script setup>
// 只负责「条件区 + 查询/重置按钮」的排版，不接管表格、分页与取数（见 paged-list design D6）。
// 业务传的 data-tour 等属性会因单根元素自动落到 el-card 上，供引导引擎命中。
defineProps({
  loading: { type: Boolean, default: false },
})

defineEmits(['search', 'reset'])
</script>

<style scoped>
.search-card {
  margin-bottom: 16px;
}
</style>
