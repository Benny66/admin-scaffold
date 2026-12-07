<template>
  <div>
    <el-card shadow="never">
      <div class="toolbar">
        <el-button v-permission="'departments:create'" type="primary" @click="openCreate()">新增部门</el-button>
      </div>

      <!-- 树形表格：row-key 必须是 id，tree-props 指向后端 BuildDepartmentTree 产出的 children -->
      <el-table
        :data="tree"
        v-loading="loading"
        border
        row-key="id"
        :tree-props="{ children: 'children' }"
        default-expand-all
      >
        <el-table-column prop="name" label="部门名" min-width="220" show-overflow-tooltip />
        <el-table-column label="负责人" width="120">
          <template #default="{ row }">{{ row.leader || '-' }}</template>
        </el-table-column>
        <el-table-column label="联系电话" width="140">
          <template #default="{ row }">{{ row.phone || '-' }}</template>
        </el-table-column>
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'" size="small">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="260" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'departments:create'" size="small" @click="openCreate(row.id)">新增下级</el-button>
            <el-button v-permission="'departments:edit'" size="small" @click="openEdit(row)">编辑</el-button>
            <el-button v-permission="'departments:delete'" size="small" type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 新增/编辑弹窗（parentID 有值 = 从「新增下级」进入，预填上级部门） -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑部门' : '新增部门'" width="480px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="上级部门">
          <!-- 数据源为 getDepartmentTree()；编辑时必须排除自身及其下级，
               否则可以把部门挂到自己的下级之下（后端会拒，但体验差） -->
          <el-tree-select
            v-model="form.parent_id"
            :data="parentOptions"
            :props="{ label: 'name', children: 'children' }"
            node-key="id"
            check-strictly
            clearable
            default-expand-all
            placeholder="不选则为顶级部门"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="部门名" required>
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="负责人">
          <el-input v-model="form.leader" />
        </el-form-item>
        <el-form-item label="联系电话">
          <el-input v-model="form.phone" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch
            v-model="form.status"
            :active-value="1"
            :inactive-value="0"
            active-text="启用"
            inactive-text="禁用"
          />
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
import {
  getDepartmentTree, createDepartment, updateDepartment, deleteDepartment,
} from '@/api'

const tree = ref([])
const loading = ref(false)

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)
const form = reactive({
  id: null, parent_id: 0, name: '', leader: '', phone: '', status: 1,
})

// 编辑时从候选上级里剔除自身——剔除该节点即同时剔除其整棵子树
const parentOptions = computed(() => {
  if (!isEdit.value || !form.id) return tree.value
  return filterOut(tree.value, form.id)
})

function filterOut(nodes, excludeId) {
  const result = []
  for (const node of nodes || []) {
    if (node.id === excludeId) continue
    result.push({ ...node, children: filterOut(node.children, excludeId) })
  }
  return result
}

async function fetchTree() {
  loading.value = true
  try {
    const res = await getDepartmentTree()
    tree.value = res.data || []
  } finally {
    loading.value = false
  }
}

function openCreate(parentId) {
  isEdit.value = false
  Object.assign(form, { id: null, parent_id: parentId || 0, name: '', leader: '', phone: '', status: 1 })
  dialogVisible.value = true
}

function openEdit(row) {
  isEdit.value = true
  Object.assign(form, {
    id: row.id,
    parent_id: row.parent_id || 0,
    name: row.name,
    leader: row.leader || '',
    phone: row.phone || '',
    status: row.status,
  })
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!form.name) {
    ElMessage.warning('请输入部门名')
    return
  }
  submitting.value = true
  try {
    // parent_id = 0 表示顶级部门（后端以 0 作为根标记，见 models/department.go 注释）
    // 部门更新为部分更新语义：未提交的字段后端不会改动
    const payload = {
      parent_id: form.parent_id || 0,
      name: form.name,
      leader: form.leader,
      phone: form.phone,
      status: form.status,
    }
    if (isEdit.value) {
      await updateDepartment(form.id, payload)
      ElMessage.success('更新成功')
    } else {
      await createDepartment(payload)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetchTree()
  } finally {
    submitting.value = false
  }
}

function handleDelete(row) {
  ElMessageBox.confirm(`确定删除部门「${row.name}」？`, '警告', { type: 'error' })
    .then(async () => {
      await deleteDepartment(row.id)
      ElMessage.success('删除成功')
      fetchTree()
    })
    .catch(() => {})
}

onMounted(() => {
  fetchTree()
})
</script>

<style scoped>
.toolbar {
  margin-bottom: 16px;
}
</style>
