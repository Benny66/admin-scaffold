// 移动端工作台配置（唯一登记点）。
//
// 登录后的落地页结构固定为三段（见 mobile/CLAUDE.md 第 1 节）：
//   ① 顶部品牌/欢迎条
//   ② 今日统计（数据来自 GET /api/dashboard/summary）
//   ③ 快捷操作宫格（"开单 / 添加" 这类新增入口都挂这里）
// 底部导航由 router 的 meta.tabbar 决定，不在这里配。
//
// 新增业务模块时只改这个文件：
//   - 统计项：后端 services/dashboard_service.go 加一条计数，这里加一条同 key 的配置
//   - 快捷操作：加一条 action，to 指向移动端自己的新增页，permission 填后端权限码
// 未登记 = 工作台看不到，所以"加完业务记得登记"是硬要求。

// 今日统计项。icon 用 Vant 图标名；permission 为空表示登录即可见。
// 与后端返回的 stats 按 key 对齐：后端多返的项在这里没配置就不展示，
// 这里配置了但后端没返回则显示「—」（占位，不留空白卡）。
export const workbenchStats = [
  { key: 'today_new_users', title: '今日新增用户', icon: 'friends-o', unit: '人', permission: 'users:view' },
  { key: 'total_users', title: '用户总数', icon: 'contact-o', unit: '人', permission: 'users:view' },
  { key: 'today_logins', title: '今日登录', icon: 'sign', unit: '次' },
  { key: 'today_operations', title: '今日操作', icon: 'records-o', unit: '条', permission: 'logs:view' },
]

// 快捷操作：宫格里每一格都是一次"新增/办理"。
//   to        目标路由（移动端必须有对应页面，禁止配不存在的路径，护栏会校验）
//   permission 后端权限码，没有权限的格子直接不渲染
//   primary    主操作：宫格首格加高亮，一个工作台只允许一个
export const quickActions = [
  {
    key: 'create-user',
    title: '新增用户',
    icon: 'add-o',
    to: '/system/user/create',
    permission: 'users:create',
    primary: true,
  },
  {
    key: 'user-list',
    title: '用户列表',
    icon: 'friends-o',
    to: '/system/user/list',
    permission: 'users:view',
  },
  {
    key: 'mine',
    title: '我的信息',
    icon: 'user-o',
    to: '/mine',
  },
]
