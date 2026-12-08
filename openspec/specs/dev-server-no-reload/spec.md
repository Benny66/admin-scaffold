# dev-server-no-reload Specification

## Purpose

TBD - created by archiving change fix-vite-dep-reload. Update Purpose after archive.

## Requirements

### Requirement: 首次访问任意路由不得触发整页刷新

开发服务器在任何「用户首次进入某路由」的时机 MUST NOT 触发 Vite 的依赖重优化（`optimized dependencies changed. reloading`）。样式与组件的引入方式 MUST 在服务启动时即可被完整扫描，不得依赖转换阶段才注入的深层导入。

#### Scenario: 冷启动后逐个进入菜单
- **WHEN** 清空 `node_modules/.vite`、启动 dev，依次首次访问部门/用户/角色/权限/字典/日志页面
- **THEN** 服务端日志不出现 `new dependencies optimized` 或 `reloading`，浏览器不整页刷新

#### Scenario: 新页面引入新的 Element Plus 组件
- **WHEN** 开发者在新页面里写了此前未用过的 `<el-xxx>`
- **THEN** 首次进入该页面仍不触发重优化（组件与样式来自入口全量注册）

### Requirement: 全量注册与显式导入保持一致

模板中的 `el-*` 组件 MUST 由入口的 `app.use(ElementPlus)` 提供；`ElMessage` 等命令式 API MUST 在使用文件里显式导入。构建配置 MUST NOT 再挂 Element Plus 的按需解析器，避免出现「注册方式与解析方式两套口径」。

#### Scenario: 校验配置唯一口径
- **WHEN** 检查 `frontend/vite.config.js`
- **THEN** 无 `unplugin-vue-components` 的 ElementPlus 解析配置，`AutoImport` 不含 `resolvers`
