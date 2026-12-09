<template>
  <!-- 关联选择：value 存主键，界面只展示名称，用户永远不需要知道 ID 是多少。
       见 AGENTS.md 第 6 节 / frontend/CLAUDE.md 第 7 节。 -->
  <el-tree-select
    v-if="tree"
    :model-value="selectValue"
    :data="treeData"
    :props="{ label: labelKey, children: childrenKey }"
    :node-key="idKey"
    :multiple="multiple"
    :clearable="clearable"
    :filterable="filterable"
    :disabled="disabled"
    :loading="loading"
    :placeholder="placeholder"
    check-strictly
    default-expand-all
    style="width: 100%"
    @update:model-value="onUpdate"
  />
  <el-select
    v-else
    :model-value="selectValue"
    :multiple="multiple"
    :clearable="clearable"
    :filterable="filterable"
    :disabled="disabled"
    :loading="loading"
    :placeholder="placeholder"
    style="width: 100%"
    @update:model-value="onUpdate"
  >
    <el-option v-for="item in flatItems" :key="item.value" :label="item.label" :value="item.value" />
  </el-select>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'

// 公共关联选择器：把「取数 + 归一 + 回显 + 加载态」收在一处，业务页只给数据源。
//
// 为什么必须有它：CRUD 表单里的外键（dept_id / role_ids …）若让用户手填 ID，
// 等于把主键暴露给客户，输错一位就绑错数据。基座规定这类字段只能走选择控件
// （AGENTS.md 第 6 节），且不许每个页面各写一份 options 归一逻辑（多份必然漂移）。
//
// 两种数据源：
//   :options="[{ id, name }]"           已有数据（字典项 / 上级页传入）
//   :load="() => getDepartmentTree()"   异步取数（列表接口、树接口）
// tree=true 走 el-tree-select（要原始树结构 + node-key），否则走 el-select。
const props = defineProps({
  modelValue: { type: [Number, String, Array], default: null },
  // 异步数据源：返回行数组，或 { data: 行数组 } 的接口响应
  load: { type: Function, default: null },
  // 同步数据源；优先级高于 load
  options: { type: Array, default: () => [] },
  // 行字段名映射：默认 id / name / children，兼容不同接口口径
  idKey: { type: String, default: 'id' },
  labelKey: { type: String, default: 'name' },
  childrenKey: { type: String, default: 'children' },
  tree: { type: Boolean, default: false },
  multiple: { type: Boolean, default: false },
  clearable: { type: Boolean, default: true },
  filterable: { type: Boolean, default: true },
  disabled: { type: Boolean, default: false },
  placeholder: { type: String, default: '请选择' },
})

const emit = defineEmits(['update:modelValue', 'loaded'])

const rows = ref([])
const loading = ref(false)

// 业务里 0 / '' 常表示「不归属任何部门」，不是合法主键：当空值处理，
// 否则选择器会把 0 当成一个真实选项显示成裸数字。
const isEmptyValue = (v) => v === 0 || v === '' || v === null || v === undefined

const selectValue = computed(() => {
  if (props.multiple) return Array.isArray(props.modelValue) ? props.modelValue : []
  return isEmptyValue(props.modelValue) ? undefined : props.modelValue
})

// 树选择要求原始树结构（配合 node-key），不做 value/label 转换
const treeData = computed(() => (props.options.length ? props.options : rows.value))

// 平铺选择器把行归一成 { value, label }
function normalize(list) {
  return (list || []).map((row) => ({
    value: row[props.idKey],
    label: row[props.labelKey],
  }))
}

const flatItems = computed(() => {
  const base = normalize(props.options.length ? props.options : rows.value)
  // 回显兜底：编辑老数据时关联项可能已不存在（或不在当前数据源里），
  // 补一个占位项，避免选择器空白但值仍在。
  const values = props.multiple
    ? Array.isArray(props.modelValue)
      ? props.modelValue
      : []
    : isEmptyValue(props.modelValue)
      ? []
      : [props.modelValue]
  const known = new Set(base.map((i) => i.value))
  const missing = values.filter((v) => !known.has(v))
  return missing.length ? [...base, ...missing.map((v) => ({ value: v, label: `未知（#${v}）` }))] : base
})

async function fetchRows() {
  if (!props.load || props.options.length) return
  loading.value = true
  try {
    const res = await props.load()
    rows.value = Array.isArray(res) ? res : (res && res.data) || []
    emit('loaded', rows.value)
  } catch (e) {
    // 取数失败不阻断表单：选择器留空，错误提示由 utils/request 的全局 toast 负责
    rows.value = []
  } finally {
    loading.value = false
  }
}

onMounted(fetchRows)
// 数据源切换（如按类型联动的字典）时重新取数
watch(() => props.load, fetchRows)

function onUpdate(value) {
  emit('update:modelValue', value)
}
</script>
