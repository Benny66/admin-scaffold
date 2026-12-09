# 设计：关联字段的选择式录入

## 为什么是「组件 + ESLint 规则」而不是只写规范

只写一条规范，AI 和新同事照样会写 `el-input v-model="form.dept_id"`；只给组件不给护栏，组件会慢慢没人用（基座里已有 SearchCard/usePagedList 的经验：有护栏的才真正普及）。因此两者一起上：组件降低「写对」的成本，规则抬高「写错」的代价。

## D1 组件形态：`LookupSelect`，同时覆盖树与平铺

- 数据源两种：`:options`（本地数组，字典/上级传入）与 `:load`（异步，返回行数组或 `{ data }`）。
- `tree` 为真时走 `el-tree-select`（需要原始树结构 + `node-key`，不能先归一成 `{value,label}`），否则走 `el-select`。
- 字段口径通过 `idKey` / `labelKey` / `childrenKey` 适配（默认 `id` / `name` / `children`），避免每个接口换一套字段就得改页面。
- 取数异常由组件吞掉（选择器留空），错误提示交给 `utils/request` 的全局 toast；无权限时不应该阻断整页（用户页原来就靠 try/catch 静默降级，这个行为保留）。

被否方案：直接在各页面写 `el-select` + `onMounted` 拉数据。否决理由：三份以上就会漂移（用户页原实现只做部门、角色另写一遍），且回显/加载态没人统一处理。

## D2 空值口径：`0` / `''` 当空，不当主键

业务里 `dept_id = 0` 表示「不归属任何部门」，不是合法主键。原实现把它直接丢给 `el-tree-select`，界面就把 `0` 渲染成一个标签。组件内统一 `isEmptyValue()`：`0 / '' / null / undefined` 一律按空处理，显示 placeholder；清空后回传 `undefined`，页面按 `form.dept_id || 0` 落库（保持原接口口径不变）。

## D3 回显兜底

编辑一条老数据时，它的关联项可能已被删除或不在当前数据源（如按条件过滤后的列表）。平铺模式下补一个 `未知（#id）` 占位项，让「值仍在」这件事可见；树模式下不注入假节点（会破坏 node-key 语义），保持原值由 el-tree-select 自身展示。

## D4 护栏形态：ESLint 模板层规则 `local/no-id-input`

- 只用 `vue-eslint-parser` 的 `defineTemplateBodyVisitor` 注册 `VElement`（自定义规则不会自动收到模板节点，这点踩过坑：直接写 `VueElement` 访问器永远不触发）。
- 命中条件限定在输入框控件 `el-input` / `van-field`：`v-model` 路径末段匹配 `_id(s)` / `Id(s)`，或 `placeholder` / `label` / `title` 文案含独立「ID」。
- 明确放行：表格列 `prop="dept_id"`、`:value="row.dept_id"`、`el-select` / `el-tree-select` / `van-picker` 绑定同名变量。规则只拦输入框，不做「看起来像外键就报错」的猜测。
- 拿不到 `parserServices` 时返回空（纯 .js 被误扫不报错）；拿到就严格判定，不做猜测性放行。

被否方案：用 sed/grep 扫源码。否决理由：无法区分 `prop="dept_id"`（合法展示）与 `v-model="form.dept_id"`（非法输入），误报会让人直接关掉检查。

## D5 落在用户页作为范例

所属部门改 `LookupSelect tree :load="loadDepartments"`，角色改 `LookupSelect multiple :options="allRoles"`。这一页同时覆盖「异步 + 树」与「本地 + 多选」两条路径，也是 `frontend/CLAUDE.md` 第 7 节示例的来源。

## 哪些文件别动

- `backend/`：接口仍收主键，本次不动。
- 其它页面（角色/权限/字典/日志）：本次不批量迁移，避免把一次「加约束」变成大范围回归。
- `eslint.config.js` 里既有的 axios / store / menu-group 规则：不加不减。
