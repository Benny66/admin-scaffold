# 变更状态

mode: standard
档位: M
形态: 规范 + 公共组件 + ESLint 护栏（PC 端落地，规则覆盖三端）
技术栈: Vue3 + Element Plus 2 + ESLint 9（flat config，vue-eslint-parser defineTemplateBodyVisitor）
验收方式: `make lint`（四端，含新规则）、`make test`（含后端 guard）、`cd frontend && npm run build`；规则负例 + 浏览器实测表单交互
更新: 2026-12-09

## 现象与根因

客户反馈：基座里 CRUD 表单的关联字段常是一个普通文本框，要使用者自己填部门 ID、角色 ID。等于把主键暴露给客户，输错一位就绑错数据。

根因是规范缺位：宪法有分层、依赖登记、菜单分组等铁律，却没有一条管表单里的关联字段；每个新模块各写一套，退化成手填 ID。

## 已定口径

1. 用户原话「在根目录 Agent 里面要加一行，CRUD 操作的时候，不能够让用户让客户去填一些 ID 之类的东西，要做关联选择下拉之类的公共主件」——要求：根 `AGENTS.md` 加条款 + 提供公共关联选择组件。
2. 字段范围：`*_id` / `*_ids` / `*Id` / `*Ids` 这类外键；表格展示列不受限。
3. 落地范围：PC 端组件 + 三端 ESLint 规则；本轮只迁移用户页两处作为范例。

## 推断口径（待确认）

1. 移动端/小程序端没有 Element Plus，规则只拦 `el-input` / `van-field`，端上选择器仍要各写各的（推断：uniapp 用 `uni-data-picker` / `picker`，未在本次实现）。若否决，需要补端上组件。
2. 取数失败由组件静默吞掉、不弹额外提示（推断：错误提示统一交给 `utils/request` 的全局 toast，避免同一错误弹两次）。若否决，需要给组件加 error 插槽/回调。

## 决策（详见 design.md）

- 组件 + 规则双管：组件降低写对成本，规则抬高写错代价（对齐 menu-group 的做法）。
- 空值口径：`0 / '' / null` 一律当空，显示 placeholder；接口仍收主键，不改后端。
- 规则用 `defineTemplateBodyVisitor`（自定义规则不写这个收不到模板节点），只拦输入框，明确放行表格 `prop` 与各类 select。

## 闸门

模式：standard
档位：M（场景 6 / 任务 9 / 1 批）
已定口径：见上「已定口径」3 条（用户本轮明确要求根宪法加约束 + 公共组件）。
推断口径（待确认）：移动端选择器未实现；组件静默吞取数异常。
范围：根宪法第 6 节、LookupSelect 组件、no-id-input 规则、用户页两处迁移、域宪法与导航同步。
非目标：不改后端接口；不批量迁移其它页面；不做表单生成器。
风险与假设：ESLint 只能覆盖已写下的代码，AI 未来若用 `el-autocomplete` 之类控件绕过规则，需要后续扩规则（已记入待确认）。

## 验收（2026-12-09）

结论：**通过（含待人工确认）**。

- 构建（验官）：`cd frontend && npm run build` 退出码 0（element-plus chunk 1,088.48 kB，与改前一致）；`make lint` 四端退出码 0；`make test` 退出码 0（`internal/guard` 与 `services`/`utils` 全绿）。
- 逻辑（验官，护栏负例）：临时写 `__smoke_id_input.vue`（`el-input v-model="form.dept_id"`、`el-input v-model="form.role_ids"`、`placeholder="请输入角色ID"`、一个合法的 `form.username`），`eslint` 精确报 3 处、`form.username` 不报；删文件后仓库全量 lint 0。首版规则写成 `VueElement` 访问器时完全不触发，改为 `defineTemplateBodyVisitor` 后才生效——已写进 design D4 备忘。
- 交互（验官，浏览器，后端 8082 + dev 5181）：
  - 部门管理新增「研发部」成功；
  - 用户表单所属部门树可选「研发部」，选中后字段显示名称而非主键；
  - 角色多选可选中「普通用户」并出现标签；
  - 新增 `testerdemo` 提交成功，列表「所属部门」列显示「研发部」；
  - 打开「编辑」回显「研发部」，请求体仍传 `dept_id` 主键（接口口径未变）。
- 视觉（验官，截图）：新增/编辑用户表单、部门树下拉、角色多选标签渲染正常；初值 `dept_id = 0` 时显示 placeholder 而非 `0`（原实现的显示 bug 一并修掉）。
- 待人工确认：① 移动端/小程序端的关联选择器本次未实现（规则已覆盖 `van-field`，但端上没有对应组件）；② 组件会静默吞掉取数异常，是否需要在无权限时给一个空态提示由产品决定。
- 证据日志：`/tmp/wb-lookup-backend.log`（后端 8082 启动）、`/tmp/wb-lookup-front.log`（dev 5181）。
