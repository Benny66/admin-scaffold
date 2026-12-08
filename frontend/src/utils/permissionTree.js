// 权限树分组构造（单一真相）：角色页「分配权限」弹窗与「权限管理」列表页共用本模块，
// 避免两个入口的分组结果出现不一致。
//
// 分组维度是权限码的资源前缀（`users:view` → `users`），不依赖后端 parent_id：
// 存量数据的 25 个权限码全为 Type: "api" 且 parent_id 为 0，按 parent_id 建树会退化成平铺。
//
// 关键约定：分组节点是**展示层合成节点，不是权限实体**。
// 它的 id 形如 `group:<分组名>`（字符串），而真实权限 id 是数字（number）——
// 这个类型差异是整套改动安全性的基础：提交前用 typeof === 'number' 一过滤，
// 分组合成 id 就不可能混进后端落库的 permission_ids。
//
// 维护提示：新模块由 `make gen` 生成后，如需中文分组名，在下方 RESOURCE_LABELS 补一行即可，
// 属可选美化、不是接入前提——未登记前缀会自动回退为前缀原文作标签，不会丢项、不会报错。

// 资源前缀 → 中文分组名。声明顺序即分组展示顺序（未登记前缀排在末尾）。
export const RESOURCE_LABELS = {
  users: '用户管理',
  roles: '角色管理',
  permissions: '权限管理',
  dict: '字典管理',
  logs: '日志管理',
  departments: '部门管理',
}

// 取不到资源前缀（权限码无冒号）时的兜底分组
const OTHER_PREFIX = 'other'
const OTHER_LABEL = '其他'

const GROUP_ORDER = Object.keys(RESOURCE_LABELS)

// 从权限码提取资源前缀；无冒号或前缀为空一律归入 other（不丢项）
function prefixOf(code) {
  if (typeof code !== 'string' || !code.includes(':')) return OTHER_PREFIX
  const prefix = code.split(':')[0].trim()
  return prefix || OTHER_PREFIX
}

// 分组排序权重：已登记前缀按 RESOURCE_LABELS 声明顺序，未登记前缀（含 other）排末尾。
// sort 在现代 JS 是稳定排序，故同权重分组保持首次出现顺序，渲染不会抖动。
function groupWeight(prefix) {
  const index = GROUP_ORDER.indexOf(prefix)
  return index === -1 ? GROUP_ORDER.length : index
}

/**
 * 把权限平铺列表按资源前缀构造成两级树。
 * @param {Array} list 后端返回的权限列表（getAllPermissions / getPermissionList）
 * @returns {Array} 一级为分组节点，二级为权限项节点；输入为空或非数组时返回 []
 */
export function buildPermissionTree(list) {
  if (!Array.isArray(list) || list.length === 0) return []

  const groups = new Map()
  list.forEach((perm) => {
    if (!perm || typeof perm !== 'object') return
    const prefix = prefixOf(perm.code)
    if (!groups.has(prefix)) {
      groups.set(prefix, {
        id: `group:${prefix}`,
        label: RESOURCE_LABELS[prefix] || (prefix === OTHER_PREFIX ? OTHER_LABEL : prefix),
        isGroup: true,
        children: [],
      })
    }
    groups.get(prefix).children.push({
      ...perm,
      // el-tree 的 props 与树形表格取的是 label，而权限实体的字段名是 name，必须补 label
      label: perm.name,
      isGroup: false,
    })
  })

  return Array.from(groups.entries())
    .sort((a, b) => groupWeight(a[0]) - groupWeight(b[0]))
    .map(([, node]) => node)
}
