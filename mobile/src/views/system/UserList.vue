<template>
  <div class="page">
    <van-nav-bar title="用户列表" left-arrow fixed placeholder @click-left="$router.back()" />

    <van-search v-model="keyword" placeholder="用户名 / 姓名 / 手机号" @search="reload" @clear="reload" />

    <van-pull-refresh v-model="refreshing" @refresh="onRefresh">
      <van-list
        v-model:loading="loading"
        :finished="finished"
        finished-text="没有更多了"
        @load="loadMore"
      >
        <van-cell
          v-for="row in list"
          :key="row.id"
          :title="row.real_name || row.username"
          :label="`${row.username}${row.dept ? ' · ' + row.dept.name : ''}`"
        >
          <template #value>
            <van-tag :type="row.status === 1 ? 'success' : 'default'">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </van-tag>
          </template>
        </van-cell>
      </van-list>
    </van-pull-refresh>

    <van-empty v-if="!loading && !list.length" description="没有匹配的用户" />
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { getUserList } from '@/api'

// 移动端列表范式：van-list 触底加载 + 下拉刷新，page 从 1 开始。
// 只认后端返回的 total 判断「到底了」：取够 total 或本页不满一页即结束。
const PAGE_SIZE = 20

const keyword = ref('')
const list = ref([])
const page = ref(0)
const total = ref(0)
const loading = ref(false)
const finished = ref(false)
const refreshing = ref(false)

async function loadMore() {
  const next = page.value + 1
  try {
    const res = await getUserList({ page: next, page_size: PAGE_SIZE, keyword: keyword.value })
    const rows = res.data?.list || []
    total.value = res.data?.total || 0
    list.value = next === 1 ? rows : [...list.value, ...rows]
    page.value = next
    finished.value = rows.length < PAGE_SIZE || list.value.length >= total.value
  } catch (e) {
    // 失败就收尾，避免 van-list 无限重试（错误提示由全局 toast 负责）
    finished.value = true
  } finally {
    loading.value = false
  }
}

async function reload() {
  page.value = 0
  total.value = 0
  list.value = []
  finished.value = false
  loading.value = true
  await loadMore()
}

async function onRefresh() {
  refreshing.value = true
  await reload()
  refreshing.value = false
}
</script>

<style scoped>
.page {
  min-height: 100%;
}
</style>
