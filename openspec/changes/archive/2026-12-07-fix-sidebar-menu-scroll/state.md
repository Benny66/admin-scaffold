# 变更状态

mode: fast
档位: S
形态: 网页（PC 后台管理系统，frontend/）
技术栈: Vue 3.4 + Vue Router 4 + Element Plus 2.6 + Vite 5
验收方式: cd frontend && npm run build（产物构建）+ make lint（含 menu-group 规则）+ 浏览器视口实测（多子菜单展开后滚到最底部）

## 三条假设（fast 模式由主理人自填，闸门披露）

1. 形态：缺陷在 PC 网页端侧边栏（`frontend/src/layout/Layout.vue`），不涉及 mobile/ 与 miniapp/。
2. 技术栈：沿用 Element Plus `el-menu` + `el-aside`，只动布局容器的滚动链路，不替换组件、不引入新依赖。
3. 验收方式：以构建 + lint 为自动门槛，滚动可达性由浏览器实测定性确认（视口高度不足以容纳全部菜单时，滚到底部能看到最后一个分组/叶子的完整标题）。

## 定档理由

S 级：目标文件为 `frontend/src/layout/Layout.vue` 单文件（如确需全局样式回退，最多再加 1 个 `frontend/src/assets/styles/` 文件，共 ≤3 个文件），无数据结构变更、无迁移、无鉴权/权限逻辑改动、任务数 ≤6，满足 fast 条件。

更新: 2026-12-07
