<template>
  <div>
    <el-card class="search-card" shadow="never">
      <el-form inline>
        <el-form-item label="关键字">
          <el-input v-model="query.keyword" placeholder="角色名/编码" clearable style="width: 220px" @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">查询</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card shadow="never">
      <div class="toolbar">
        <el-button v-permission="'roles:create'" type="primary" @click="openCreate">新增角色</el-button>
      </div>

      <el-table :data="list" v-loading="loading" border stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="name" label="角色名" width="140" />
        <el-table-column prop="code" label="编码" width="140" />
        <el-table-column prop="description" label="描述" />
        <el-table-column prop="sort" label="排序" width="80" />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'" size="small">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="240" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'roles:edit'" size="small" @click="openEdit(row)">编辑</el-button>
            <el-button v-permission="'roles:edit'" size="small" type="primary" @click="openAssign(row)">分配权限</el-button>
            <el-button v-permission="'roles:delete'" size="small" type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        class="pagination"
        :current-page="query.page"
        :page-size="query.page_size"
        :total="total"
        layout="total, prev, pager, next"
        @current-change="handlePageChange"
      />
    </el-card>

    <!-- 新增/编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑角色' : '新增角色'" width="420px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="角色名" required>
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="编码" required>
          <el-input v-model="form.code" :disabled="isEdit" placeholder="如 user / admin" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
        <!-- 数据范围：并入角色弹窗，不新增独立菜单；resource 字段不出现在界面上 -->
        <el-form-item v-if="isEdit" label="数据范围">
          <el-select v-model="form.scope" placeholder="未配置（全量）" style="width: 100%">
            <el-option v-for="opt in scopeOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
          <el-tree
            v-if="form.scope === 'custom'"
            ref="deptTreeRef"
            class="scope-tree"
            :data="deptTree"
            show-checkbox
            check-strictly
            node-key="id"
            :props="{ label: 'name', children: 'children' }"
            default-expand-all
          />
          <div class="scope-tip">未配置 = 全量可见；本部门档要求用户已归属部门，否则列表为空</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- 分配权限弹窗 -->
    <el-dialog v-model="assignVisible" title="分配权限" width="480px">
      <el-tree
        v-if="permissionTree.length > 0"
        ref="treeRef"
        :data="permissionTree"
        show-checkbox
        node-key="id"
        :props="{ label: 'label', children: 'children' }"
        default-expand-all
      />
      <el-empty v-else description="暂无权限数据" :image-size="60" />
      <template #footer>
        <el-button @click="assignVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleAssign">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  getRoleList, createRole, updateRole, deleteRole,
  getAllPermissions, getRolePermissions, assignPermissionsToRole,
  getDepartmentTree, getRoleDataScope, setRoleDataScope,
} from '@/api'
import { buildPermissionTree } from '@/utils/permissionTree'

const list = ref([])
const total = ref(0)
const loading = ref(false)
const query = reactive({ page: 1, page_size: 10, keyword: '' })

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)
const form = reactive({ id: null, name: '', code: '', description: '', sort: 0, scope: '' })

// 五档文案必须与 specs/data-scope/spec.md 的语义表逐条对应，顺序即 spec 表顺序
const scopeOptions = [
  { label: '全部数据', value: 'all' },
  { label: '本部门及下级数据', value: 'dept_and_child' },
  { label: '本部门数据', value: 'dept' },
  { label: '仅本人数据', value: 'self' },
  { label: '自定义部门数据', value: 'custom' },
]

const deptTree = ref([])
const deptTreeRef = ref(null)

const assignVisible = ref(false)
const assignRoleId = ref(null)
const permissionTree = ref([])
const treeRef = ref(null)

async function fetchList() {
  loading.value = true
  try {
    const res = await getRoleList(query)
    list.value = res.data.list
    total.value = res.data.total
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  query.page = 1
  fetchList()
}
function handleReset() {
  query.keyword = ''
  handleSearch()
}
function handlePageChange(p) {
  query.page = p
  fetchList()
}

function openCreate() {
  isEdit.value = false
  Object.assign(form, { id: null, name: '', code: '', description: '', sort: 0, scope: '' })
  dialogVisible.value = true
}
async function openEdit(row) {
  isEdit.value = true
  Object.assign(form, {
    id: row.id, name: row.name, code: row.code, description: row.description, sort: row.sort, scope: '',
  })
  dialogVisible.value = true
  await loadDeptTree()
  try {
    // 无规则的存量角色：后端返回 scope 空串 → 界面显示「未配置（全量）」占位，
    // 不得替管理员默认选中某一档（尤其不能默认 self）
    const res = await getRoleDataScope(row.id)
    form.scope = res.data?.scope || ''
    setTimeout(() => {
      deptTreeRef.value?.setCheckedKeys(res.data?.dept_ids || [])
    }, 100)
  } catch (e) {
    form.scope = ''
  }
}

// 部门树是唯一数据源，一次会话内只取一次
async function loadDeptTree() {
  if (deptTree.value.length > 0) return
  try {
    const res = await getDepartmentTree()
    deptTree.value = res.data || []
  } catch (e) {
    // 无 departments:view 时选择器为空，不影响角色本身的编辑
    deptTree.value = []
  }
}

// 只有 custom 档携带部门集合；其余档位固定不传（后端会清空历史集合）
function collectDeptIds() {
  if (form.scope !== 'custom') return []
  return deptTreeRef.value?.getCheckedKeys() || []
}

async function handleSubmit() {
  if (!form.name || !form.code) {
    ElMessage.warning('请填写角色名和编码')
    return
  }
  // custom 档必须至少选一个部门（后端也会拒，但先拦一次省一个来回）
  if (isEdit.value && form.scope === 'custom' && collectDeptIds().length === 0) {
    ElMessage.warning('自定义部门数据至少选择一个部门')
    return
  }
  submitting.value = true
  try {
    if (isEdit.value) {
      await updateRole(form.id, { name: form.name, description: form.description, sort: form.sort })
      // 角色更新成功后再落范围配置；scope 为空串代表管理员未配置过，
      // 不提交（后端只接受五档取值，空串会被按「无效档位」拒绝）
      if (form.scope) {
        await setRoleDataScope(form.id, { scope: form.scope, dept_ids: collectDeptIds() })
      }
      ElMessage.success('更新成功')
    } else {
      await createRole({ name: form.name, code: form.code, description: form.description, sort: form.sort })
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetchList()
  } finally {
    submitting.value = false
  }
}

function handleDelete(row) {
  ElMessageBox.confirm(`确定删除角色「${row.name}」？`, '警告', { type: 'error' })
    .then(async () => {
      await deleteRole(row.id)
      ElMessage.success('删除成功')
      fetchList()
    })
    .catch(() => {})
}

// 收集树里真实权限项的 id（分组节点的 id 是字符串前缀 group: + 分组名，不是权限实体，必须排除）
function collectPermissionIds(nodes) {
  const ids = []
  nodes.forEach((node) => {
    if (node.isGroup) {
      ids.push(...collectPermissionIds(node.children || []))
    } else {
      ids.push(node.id)
    }
  })
  return ids
}

async function openAssign(row) {
  assignRoleId.value = row.id
  // 按权限码资源前缀分组构树（与权限管理列表页共用同一套逻辑）
  const permsRes = await getAllPermissions()
  const perms = permsRes.data || []
  permissionTree.value = buildPermissionTree(perms)

  // 回显已分配权限：只喂真实权限 id，历史脏值/分组合成 id 用当前树做存在性过滤挡掉
  const assignedRes = await getRolePermissions(row.id)
  const assigned = assignedRes.data || []
  const validIds = new Set(collectPermissionIds(permissionTree.value))
  const checkedIds = assigned.filter((id) => validIds.has(id))
  assignVisible.value = true
  setTimeout(() => {
    treeRef.value?.setCheckedKeys(checkedIds)
  }, 100)
}

async function handleAssign() {
  // 勾选一级分组会连带勾中该组全部权限项，但 getCheckedKeys 同时返回分组节点本身
  // （分组节点的 id 是字符串，不是权限实体）——这一行过滤是本次唯一会写出脏数据的地方，不要省
  const checkedKeys = (treeRef.value?.getCheckedKeys() || []).filter((k) => typeof k === 'number')
  submitting.value = true
  try {
    await assignPermissionsToRole(assignRoleId.value, { permission_ids: checkedKeys })
    ElMessage.success('权限分配成功')
    assignVisible.value = false
  } finally {
    submitting.value = false
  }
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
.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}
.scope-tree {
  margin-top: 8px;
  width: 100%;
  max-height: 220px;
  overflow: auto;
  border: 1px solid var(--el-border-color);
  border-radius: 4px;
  padding: 4px;
}
.scope-tip {
  margin-top: 4px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  line-height: 1.5;
}
</style>
