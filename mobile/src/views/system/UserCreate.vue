<template>
  <div class="page">
    <van-nav-bar title="新增用户" left-arrow fixed placeholder @click-left="$router.back()" />

    <van-form @submit="handleSubmit">
      <van-cell-group inset>
        <van-field
          v-model="form.username"
          name="username"
          label="用户名"
          placeholder="登录用户名"
          required
          :rules="[{ required: true, message: '请填写用户名' }]"
        />
        <van-field v-model="form.real_name" label="姓名" placeholder="真实姓名" />
        <van-field
          v-model="form.phone"
          label="手机号"
          type="tel"
          maxlength="11"
          placeholder="11 位手机号"
        />
      </van-cell-group>

      <van-cell-group inset>
        <!-- 关联字段一律用选择器，禁止手填 ID（AGENTS.md 第 6 节） -->
        <van-field
          v-model="deptName"
          label="所属部门"
          placeholder="不选择则不归属任何部门"
          readonly
          is-link
          @click="openDeptPicker"
        />
        <van-field
          v-model="roleNames"
          label="角色"
          placeholder="请选择角色"
          readonly
          is-link
          @click="rolePopup = true"
        />
      </van-cell-group>

      <div class="submit">
        <van-button type="primary" block round native-type="submit" :loading="submitting">保存</van-button>
      </div>
    </van-form>

    <!-- 部门：树接口拍平成一层，用「上级 / 下级」文字表达层级，避免移动端做多列联动 -->
    <van-popup v-model:show="deptPopup" position="bottom" round>
      <van-picker
        :columns="deptColumns"
        title="选择部门"
        @cancel="deptPopup = false"
        @confirm="onDeptConfirm"
      />
    </van-popup>

    <!-- 角色：多选，确认后回填名称 -->
    <van-popup v-model:show="rolePopup" position="bottom" round>
      <div class="role-popup">
        <div class="role-title">选择角色</div>
        <van-checkbox-group v-model="form.role_ids">
          <van-cell
            v-for="r in roles"
            :key="r.id"
            :title="r.name"
            clickable
            @click="toggleRole(r.id)"
          >
            <template #right-icon>
              <van-checkbox :name="r.id" @click.stop />
            </template>
          </van-cell>
        </van-checkbox-group>
        <div class="role-actions">
          <van-button block round @click="rolePopup = false">完成</van-button>
        </div>
      </div>
    </van-popup>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { showToast } from 'vant'
import { createUser, getAllRoles, getDepartmentTree } from '@/api'

const router = useRouter()

const form = reactive({ username: '', real_name: '', phone: '', dept_id: 0, role_ids: [] })
const submitting = ref(false)

const deptPopup = ref(false)
const deptTree = ref([])
const deptName = ref('')

const rolePopup = ref(false)
const roles = ref([])
const roleNames = computed(() =>
  roles.value
    .filter((r) => form.role_ids.includes(r.id))
    .map((r) => r.name)
    .join('、')
)

// 树 → 单列 picker：value 仍是主键，text 用「/」表达层级
function flatten(nodes, prefix = '') {
  return (nodes || []).flatMap((n) => {
    const text = prefix ? `${prefix} / ${n.name}` : n.name
    return [{ text, value: n.id }, ...flatten(n.children, text)]
  })
}
const deptColumns = computed(() => flatten(deptTree.value))

function openDeptPicker() {
  deptPopup.value = true
}

function onDeptConfirm({ selectedOptions }) {
  const hit = selectedOptions && selectedOptions[0]
  form.dept_id = hit ? hit.value : 0
  deptName.value = hit ? hit.text : ''
  deptPopup.value = false
}

function toggleRole(id) {
  const i = form.role_ids.indexOf(id)
  if (i >= 0) form.role_ids.splice(i, 1)
  else form.role_ids.push(id)
}

async function handleSubmit() {
  submitting.value = true
  try {
    const res = await createUser({
      username: form.username,
      real_name: form.real_name,
      phone: form.phone,
      dept_id: form.dept_id || 0,
      role_ids: form.role_ids,
      status: 1,
    })
    if (res.code === 200) {
      showToast('创建成功')
      // 回工作台（返回而不是 push：统计会在 onActivated 里刷新）
      router.replace('/')
    }
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  // 关联数据源：无权限时静默为空，不阻断新增（部门/角色都是可选项）
  try {
    const res = await getAllRoles()
    roles.value = res.data || []
  } catch (e) {
    roles.value = []
  }
  try {
    const res = await getDepartmentTree()
    deptTree.value = res.data || []
  } catch (e) {
    deptTree.value = []
  }
})
</script>

<style scoped>
.page {
  min-height: 100%;
  padding-bottom: 24px;
}
.submit {
  padding: 24px 16px;
}
.role-popup {
  padding: 16px 0 24px;
}
.role-title {
  font-size: 15px;
  font-weight: 600;
  text-align: center;
  margin-bottom: 8px;
}
.role-actions {
  padding: 16px;
}
</style>
