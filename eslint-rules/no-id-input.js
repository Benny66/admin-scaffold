// 自定义 ESLint 规则：把「关联字段禁止手填 ID」编译成模板层红灯。
//
// 作用域：三端所有 .vue（由 eslint.config.js 通过 files 限定）。
//
// 背景：CRUD 表单里凡是外键类字段（department_id / role_ids / userId …），
// 让使用者手输 ID 等于把数据库主键暴露给客户，输错一位就绑错数据。基座统一要求
// 走「关联选择」：PC 用 components/LookupSelect.vue（树/下拉），移动端/小程序用
// 对应 picker，数据源来自列表接口或字典。
//
// 命中条件（只针对输入框控件 el-input / van-field）：
//   1. v-model 绑定的变量路径最后一段以 _id / _ids / Id / Ids 结尾
//   2. placeholder / label / title 文案里出现独立的「ID」字样（如「部门ID」）
//
// 允许：表格列展示 `prop="dept_id"`、`:value="row.dept_id"`、el-select /
// el-tree-select / van-picker 绑定同名变量——规则只看输入框控件。
//
// 注意：自定义规则不会自动收到模板节点，必须通过 vue-eslint-parser 的
// defineTemplateBodyVisitor 注册 VElement 访问器（插件内置规则也是这么做的）。
// 拿不到 parserServices（例如误用于纯 .js）时直接放行，而不是报错。

const INPUT_COMPONENTS = new Set(['el-input', 'van-field'])

// 取 MemberExpression 链的完整路径（form.dept_id → 'form.dept_id'）
function memberPath(node) {
  if (!node) return ''
  if (node.type === 'Identifier') return node.name
  if (node.type === 'MemberExpression' && !node.computed) {
    const left = memberPath(node.object)
    const right = node.property && node.property.name
    return left && right ? `${left}.${right}` : ''
  }
  return ''
}

// 外键命名判定：dept_id / role_ids / deptId / roleIds
function isForeignKeyPath(path) {
  const last = path.split('.').pop() || ''
  return /(_ids?|Ids?)$/.test(last)
}

// 文案里是否出现独立的「ID」（避免把 GUID / IDEA 这类单词误判）
function mentionsId(text) {
  return /(^|[^A-Za-z])ID([^A-Za-z]|$)/.test(String(text || ''))
}

export default {
  meta: {
    type: 'problem',
    docs: {
      description: 'CRUD 表单里的关联字段必须用选择组件，不得让用户手填 ID',
    },
    schema: [],
    messages: {
      idInput:
        '「{{path}}」是关联字段，禁止用输入框让用户手填 ID；请改用 components/LookupSelect.vue（树/下拉）或对应端的 picker',
      idPlaceholder:
        '输入框文案「{{text}}」在要求用户填 ID；关联字段请改用 components/LookupSelect.vue（树/下拉）',
    },
  },

  create(context) {
    const sourceCode = context.sourceCode || context.getSourceCode()
    const services = sourceCode.parserServices || {}
    if (typeof services.defineTemplateBodyVisitor !== 'function') return {}

    return services.defineTemplateBodyVisitor({
      VElement(node) {
        const tag = node.rawName || node.name
        if (!INPUT_COMPONENTS.has(tag)) return

        const attrs = (node.startTag && node.startTag.attributes) || []
        for (const attr of attrs) {
          // v-model="form.dept_id"
          if (attr.directive) {
            const directive = attr.key && attr.key.name && attr.key.name.name
            if (directive !== 'model') continue
            const expr = attr.value && attr.value.expression
            const path = memberPath(expr)
            if (path && isForeignKeyPath(path)) {
              context.report({ node: attr, messageId: 'idInput', data: { path } })
            }
            continue
          }

          // placeholder="部门ID" / label="角色ID"
          const attrName = attr.key && (attr.key.rawName || attr.key.name)
          if (attrName !== 'placeholder' && attrName !== 'label' && attrName !== 'title') continue
          const text = attr.value && attr.value.value
          if (mentionsId(text)) {
            context.report({ node: attr, messageId: 'idPlaceholder', data: { text } })
          }
        }
      },
    })
  },
}
