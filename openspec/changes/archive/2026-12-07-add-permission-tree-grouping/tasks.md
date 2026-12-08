# Tasks: add-permission-tree-grouping

> 纯前端改造，三个文件。核心风险只有一个：**分组节点是展示层合成的，绝不能被当成权限 id 提交**。
> 一旦漏掉这个过滤，`permission_ids` 里会混进 `group:users` 之类的非法值，后端按 id 落库时要么报错、要么写入脏关联。

## 1. 分组构造（单一真相）

- [x] 1.1 新建 `frontend/src/utils/permissionTree.js`，导出 `buildPermissionTree(list)` 与 `RESOURCE_LABELS`：
      按 `code` 的 `:` 前缀分组（`users:view` → `users`），一级分组、二级权限项；
      `RESOURCE_LABELS` 覆盖当前 6 个资源（`users` 用户管理、`roles` 角色管理、`permissions` 权限管理、
      `dict` 字典管理、`logs` 日志管理、`departments` 部门管理），未登记前缀**回退为前缀原文作标签**（不丢项、不抛错），
      并在文件注释写明「新模块 `make gen` 后如需中文分组名在此补一行，属可选美化、不是接入前提」；
      分组节点形如 `{ id: 'group:users', label: '用户管理', isGroup: true, children: [...] }`——
      **`id` 用字符串，与真实权限 id（number）类型可区分**；权限项节点保留原始字段并补 `isGroup: false`；
      输入为空或非数组返回 `[]`；分组顺序按 `RESOURCE_LABELS` 声明顺序稳定（未登记前缀排末尾），避免渲染抖动

## 2. 分配权限弹窗（role/index.vue）

- [x] 2.1 改 `frontend/src/views/system/role/index.vue` 的 `openAssign`：删掉页面内那套按 `parent_id` 就地构树的逻辑
      （种子数据 `parent_id` 全为 0，所以它渲染出来就是平铺），改用 `buildPermissionTree(perms)`；
      `el-tree` 的 `:props` 改为 `{ label: 'label', children: 'children' }`；
      **分组行允许勾选**（用于「勾整组 = 全选该组」，这是 spec 第三个 Scenario 的要求），
      但分组 id 是字符串、必须在提交时被过滤掉，不得进入 `permission_ids`
- [x] 2.2 同文件 `handleAssign` 与回显：提交前过滤 `checkedKeys.filter((k) => typeof k === 'number')`，
      只提交真实权限 id；`setCheckedKeys` 回显同样只传真实 id（对 `assigned` 做存在性过滤，防历史脏值）；
      确认父级联动符合 spec——勾整组提交整组、只勾部分时半选且不导致其余项被提交

## 3. 权限管理列表页（permission/index.vue）

- [x] 3.1 改 `frontend/src/views/system/permission/index.vue`：`el-table` 加 `row-key="id"`、
      `:tree-props="{ children: 'children' }"`、`default-expand-all`，数据源改为 `buildPermissionTree(list)`；
      `code`/`type`/`sort`/`status` 列在分组行留空或显示「—」；操作列「编辑」「删除」对 `row.isGroup === true`
      MUST 禁用；空数据或请求失败时展示 `el-empty`，不渲染空分组

## 4. 验证

- [x] 4.1 `cd frontend && npm run build` 通过；`make lint` 通过（含 `eslint-rules/menu-group.js`）
- [x] 4.2 浏览器实测（无头 Chrome + 真实登录）：① 分配弹窗出现 6 个分组、默认展开；
      ② 勾选某分组后该组全选；③ 只勾部分时分组半选；④ 点「确定」后抓请求体，`permission_ids` 全是数字、
      无 `group:` 前缀；⑤ 重开同角色勾选状态一致；⑥ 权限列表页分组行可展开、编辑/删除不可点，叶子行操作正常
