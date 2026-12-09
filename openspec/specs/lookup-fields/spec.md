# lookup-fields Specification

## Purpose

TBD - created by archiving change add-lookup-field-rule. Update Purpose after archive.

## Requirements

### Requirement: CRUD 表单的关联字段必须用选择控件

增删查改表单里表示关联关系的主键字段（`*_id` / `*_ids` / `*Id` / `*Ids`）MUST 使用选择控件录入（下拉、树选择、穿梭框），MUST NOT 提供让使用者手填 ID 的文本框；输入框的 placeholder / label MUST NOT 要求用户填 ID。选择控件 MUST 展示可读名称，主键由控件回填。

PC 端唯一范例为 `frontend/src/components/LookupSelect.vue`；该约束 MUST 由 ESLint 规则静态强制，违反即 `make lint` 失败。

#### Scenario: 新增带关联字段的页面
- **WHEN** 开发者在 CRUD 表单里写 `<el-input v-model="form.dept_id" />`
- **THEN** `make lint` 报错 `local/no-id-input`，提示改用 `components/LookupSelect.vue`

#### Scenario: 输入框文案要求填 ID
- **WHEN** 开发者写 `<el-input v-model="form.manager" placeholder="请输入负责人ID" />`
- **THEN** `make lint` 报错，提示文案在要求用户填 ID

#### Scenario: 合法用法不被误伤
- **WHEN** 页面里出现 `<el-table-column prop="dept_id" />`、`:value="row.dept_id"`、`el-select` / `el-tree-select` / `van-picker` 绑定 `dept_id`
- **THEN** `make lint` 通过，不产生任何报告

### Requirement: LookupSelect 支持树/平铺、本地/异步与回显兜底

`LookupSelect` MUST 同时支持「本地数组（`options`）」与「异步取数（`load`）」，`tree` 为真时渲染树选择，否则渲染平铺下拉；字段口径 MUST 可通过 `idKey` / `labelKey` / `childrenKey` 适配。表单值 `0` / `''` / `null` MUST 按空值处理并显示 placeholder，不得把 `0` 当成可读名称渲染。编辑老数据时关联项缺失，MUST 有可见兜底（平铺模式显示「未知（#id）」）而不是静默空白。取数失败 MUST NOT 阻断页面渲染。

#### Scenario: 树选择回显与提交
- **WHEN** 用户在用户表单里选择「研发部」并提交
- **THEN** 列表「所属部门」列显示「研发部」，接口收到的是该部门的主键而非名称

#### Scenario: 空值不显示 0
- **WHEN** 打开新增表单，`form.dept_id` 初值为 `0`
- **THEN** 部门选择器显示 placeholder「不选择则不归属任何部门」，不显示 `0`

#### Scenario: 无权限时静默降级
- **WHEN** 账号没有 `departments:view` 权限，打开用户表单
- **THEN** 部门选择器为空但页面正常可用，用户列表不受影响
