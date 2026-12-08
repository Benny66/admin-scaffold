<template>
  <div>
    <SearchCard :loading="loading" @search="handleSearch" @reset="handleReset">
      <el-form-item label="关键字">
        <el-input v-model="query.keyword" placeholder="用户名/路径" clearable style="width: 220px" @keyup.enter="handleSearch" />
      </el-form-item>
    </SearchCard>

    <el-card shadow="never">
      <el-tabs v-model="activeTab" @tab-change="handleTabChange">
        <el-tab-pane label="操作日志" name="operation" />
        <el-tab-pane label="登录日志" name="login" />
      </el-tabs>

      <div class="toolbar">
        <el-button v-if="activeTab === 'operation' && appStore.isAdmin" type="danger" @click="handleClear">清空操作日志</el-button>
      </div>

      <!-- 操作日志 -->
      <el-table v-if="activeTab === 'operation'" :data="list" v-loading="loading" border stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="username" label="用户" width="100" />
        <el-table-column prop="method" label="方法" width="80">
          <template #default="{ row }">
            <el-tag size="small">{{ row.method }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="path" label="路径" />
        <el-table-column prop="ip" label="IP" width="130" />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'" size="small">
              {{ EnumLogStatus.labelOf(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="duration" label="耗时(ms)" width="90" />
        <el-table-column prop="created_at" label="时间" width="180" />
      </el-table>

      <!-- 登录日志 -->
      <el-table v-else :data="list" v-loading="loading" border stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="username" label="用户" width="120" />
        <el-table-column prop="ip" label="IP" width="130" />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'" size="small">
              {{ EnumLogStatus.labelOf(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="fail_msg" label="失败原因" />
        <el-table-column prop="login_time" label="登录时间" width="180" />
      </el-table>

      <el-pagination
        class="pagination"
        :current-page="page"
        :page-size="pageSize"
        :total="total"
        layout="total, prev, pager, next"
        @current-change="handlePageChange"
      />
    </el-card>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getOperationLogList, getLoginLogList, clearOperationLog } from '@/api'
import { useAppStore } from '@/stores/app'
import { usePagedList } from '@/composables/usePagedList'
import SearchCard from '@/components/SearchCard.vue'
import { EnumLogStatus } from '@/shared/enums'

const appStore = useAppStore()
const activeTab = ref('operation')

// 两个 tab 共用一套分页状态，fetcher 按当前 tab 取不同接口
const { list, total, loading, query, page, pageSize, fetch, search, reset, handlePageChange } = usePagedList({
  fetcher: (params) =>
    activeTab.value === 'operation' ? getOperationLogList(params) : getLoginLogList(params),
  query: { keyword: '' },
  pageSize: 10,
})

const handleSearch = search
const handleReset = reset

function handleTabChange() {
  search()
}

function handleClear() {
  ElMessageBox.confirm('确定清空所有操作日志？此操作不可恢复', '警告', { type: 'error' })
    .then(async () => {
      await clearOperationLog()
      ElMessage.success('清空成功')
      fetch()
    })
    .catch(() => {})
}

</script>

<style scoped>
.toolbar {
  margin-bottom: 16px;
}
.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}
</style>
