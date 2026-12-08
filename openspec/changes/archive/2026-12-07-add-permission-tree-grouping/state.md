# 变更状态

mode: fast
档位: S
形态: 网页前端（PC 后台管理，frontend/）
技术栈: Vue 3.4 + Element Plus 2.6 + Vite 5（el-tree / el-table 树形模式）
验收方式: cd frontend && npm run build + make lint + 浏览器实测（分配弹窗勾选/回显/提交、权限列表页树形展开）+ 用户手测确认

## 三条假设（fast 模式由主理人自填，闸门披露）

1. 形态：缺陷与改造都只在 PC 网页端，不涉及 mobile/ 与 miniapp/；不新增后端接口。
2. 技术栈：沿用 Element Plus 的 `el-tree` 与 `el-table` 树形模式（`row-key` + `tree-props`），
   不引入任何新依赖，不改 `package.json`。
3. 验收方式：构建 + lint 为自动门槛；树形分组正确性、勾选联动与提交内容由浏览器实测确认，
   「点确定后是否真的只存了权限 id」需用户手测（本次无接口层变更，后端仍按 id 集合落库）。

## 定档理由

S 级：目标文件为 `frontend/src/views/system/role/index.vue`、`frontend/src/views/system/permission/index.vue`
与新建的 `frontend/src/utils/permissionTree.js`，共 3 个文件；无数据结构变更、无迁移、无鉴权语义变更
（只改展示与勾选，权限判定逻辑一行不动）；任务 5 条，满足 fast 条件。

## 已定口径（用户在澄清阶段拍板）

1. **层级来源**：前端按权限码的资源前缀（`users:` / `roles:` / `dict:` / `departments:` / `permissions:` / `logs:`）
   推导分组，渲染两级树。**不改后端数据结构、不做数据迁移**，存量库立即生效。
2. **改造范围**：角色页「分配权限」弹窗 + 「权限管理」列表页（`/system/permission`）两处都改树形，
   两个入口看到的结构必须一致。

## 现状与根因

角色页弹窗本来就有 `el-tree`，但 25 个权限码的 `parent_id` 全为 `0`（种子数据都是 `Type: "api"`、
没有菜单级节点），所以树退化成平铺；权限列表页则是纯平铺的 `el-table`。

更新: 2026-12-07
