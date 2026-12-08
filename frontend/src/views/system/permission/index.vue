<template>
  <div>
    <el-card class="search-card" shadow="never">
      <el-form inline>
        <el-form-item label="关键字">
          <el-input v-model="query.keyword" placeholder="权限名/编码" clearable style="width: 220px" @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">查询</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card shadow="never">
      <div class="toolbar">
        <el-button v-permission="'permissions:create'" type="primary" @click="openCreate">新增权限</el-button>
      </div>

      <el-table
        :data="treeList"
        v-loading="loading"
        row-key="id"
        :tree-props="{ children: 'children' }"
        default-expand-all
        border
        stripe
      >
        <el-table-column label="ID" width="70">
          <template #default="{ row }">{{ row.isGroup ? '' : row.id }}</template>
        </el-table-column>
        <el-table-column label="权限名" width="150">
          <template #default="{ row }">{{ row.isGroup ? row.label : row.name }}</template>
        </el-table-column>
        <el-table-column label="权限编码">
          <template #default="{ row }">{{ row.isGroup ? '—' : row.code }}</template>
        </el-table-column>
        <el-table-column label="类型" width="100">
          <template #default="{ row }">
            <el-tag v-if="!row.isGroup" size="small">{{ typeLabel(row.type) }}</el-tag>
            <span v-else>—</span>
          </template>
        </el-table-column>
        <el-table-column label="排序" width="70">
          <template #default="{ row }">{{ row.isGroup ? '—' : row.sort }}</template>
        </el-table-column>
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag v-if="!row.isGroup" :type="row.status === 1 ? 'success' : 'danger'" size="small">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
            <span v-else>—</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <!-- 分组节点是展示层合成节点，不是权限实体：操作一律禁用并说明原因 -->
            <el-tooltip v-if="row.isGroup" content="分组不可编辑" placement="top">
              <span class="group-actions">
                <el-button size="small" disabled>编辑</el-button>
                <el-button size="small" type="danger" disabled>删除</el-button>
              </span>
            </el-tooltip>
            <template v-else>
              <el-button v-permission="'permissions:edit'" size="small" @click="openEdit(row)">编辑</el-button>
              <el-button v-permission="'permissions:delete'" size="small" type="danger" @click="handleDelete(row)">删除</el-button>
            </template>
          </template>
        </el-table-column>
        <template #empty>
          <el-empty description="暂无权限数据" :image-size="80" />
        </template>
      </el-table>
    </el-card>

    <!-- 新增/编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑权限' : '新增权限'" width="460px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="权限名" required>
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="权限编码" required>
          <el-input v-model="form.code" :disabled="isEdit" placeholder="如 users:view" />
        </el-form-item>
        <el-form-item label="类型">
          <el-select v-model="form.type" style="width: 100%">
            <el-option label="菜单" value="menu" />
            <el-option label="按钮" value="button" />
            <el-option label="接口" value="api" />
          </el-select>
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getAllPermissions, createPermission, updatePermission, deletePermission } from '@/api'
import { buildPermissionTree } from '@/utils/permissionTree'

const list = ref([])
const loading = ref(false)
const query = reactive({ keyword: '' })

// 树形表格的唯一数据源：按权限码资源前缀分组（与角色页分配弹窗同一套构造逻辑）。
// 列表页取全量数据（不分页）：分页与树形是结构性冲突——父节点在前一页、子节点在后一页时，
// 用户看到的就不是树了。关键字检索随之下沉到前端过滤。
const treeList = computed(() => {
  const keyword = query.keyword.trim().toLowerCase()
  const source = keyword
    ? list.value.filter((perm) => {
      const name = (perm.name || '').toLowerCase()
      const code = (perm.code || '').toLowerCase()
      return name.includes(keyword) || code.includes(keyword)
    })
    : list.value
  return buildPermissionTree(source)
})

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)
const form = reactive({ id: null, name: '', code: '', type: 'api', sort: 0 })

function typeLabel(type) {
  return { menu: '菜单', button: '按钮', api: '接口' }[type] || type
}

async function fetchList() {
  loading.value = true
  try {
    // 全量拉取（权限是配置类数据，规模远不到需要分页；树形展示要求数据完整）
    const res = await getAllPermissions()
    list.value = res.data || []
  } catch (e) {
    // 请求失败按空态展示（拦截器已提示错误），不残留上一次的树
    list.value = []
  } finally {
    loading.value = false
  }
}

// 关键字过滤完全在前端（见 treeList），查询/重置都不打网络：
// 这里的请求拿到的是同一份全量数据，会让后来的人误以为过滤在服务端。
function handleSearch() {
  query.keyword = query.keyword.trim()
}
function handleReset() {
  query.keyword = ''
}

function openCreate() {
  isEdit.value = false
  Object.assign(form, { id: null, name: '', code: '', type: 'api', sort: 0 })
  dialogVisible.value = true
}
function openEdit(row) {
  isEdit.value = true
  Object.assign(form, { id: row.id, name: row.name, code: row.code, type: row.type, sort: row.sort })
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!form.name || !form.code) {
    ElMessage.warning('请填写权限名和编码')
    return
  }
  submitting.value = true
  try {
    if (isEdit.value) {
      await updatePermission(form.id, { name: form.name, type: form.type, sort: form.sort })
      ElMessage.success('更新成功')
    } else {
      await createPermission({ name: form.name, code: form.code, type: form.type, sort: form.sort })
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetchList()
  } finally {
    submitting.value = false
  }
}

function handleDelete(row) {
  ElMessageBox.confirm(`确定删除权限「${row.name}」？`, '警告', { type: 'error' })
    .then(async () => {
      await deletePermission(row.id)
      ElMessage.success('删除成功')
      fetchList()
    })
    .catch(() => {})
}

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.search-card {
  margin-bottom: 16px;
}
.toolbar {
  margin-bottom: 16px;
}
/* 分组行：禁用按钮需要一层真实元素承接 Tooltip（disabled 的按钮不派发鼠标事件） */
.group-actions {
  display: inline-flex;
  align-items: center;
}
</style>
