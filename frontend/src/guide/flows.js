// 引导内容表：业务侧唯一需要维护的文件。
//
// 字段契约（与 docs/基座可抽取能力-功能描述.md P0-1 一致）：
//   GUIDE_VERSION  数字。版本 +1 后所有账号的「已看过」记录失效，重新引导一次。
//   GUIDE_FLOWS    流程数组。
//     key          流程唯一标识，重看入口与 useGuide().start(key) 都用它。
//     title/desc   重看入口列表里的标题与一句话说明。
//     permission   字符串或数组（任一满足）；不满足则整条流程不展示、不自动启动。
//     auto         是否在首次进入时自动启动（仅登录后、且当前路由能命中该流程时）。
//     steps[].route      该步所在路由，与当前路由不同时引擎会先跳转再等目标出现。
//     steps[].target     对应页面里 data-tour 的值。
//     steps[].placement  top / bottom / left / right，空间不足时引擎自动翻转。
//     steps[].permission 可选；不满足则跳过该步且不计入进度总数。
//
// 增加引导不需要改引擎：页面加 data-tour → 这里加一条步骤 → 跑 make smoke-guide 校验。
export const GUIDE_VERSION = 1

export const GUIDE_FLOWS = [
  {
    key: 'system-user',
    title: '用户管理怎么用',
    desc: '先筛人、再建人、最后在表格里核对与维护',
    permission: 'users:view',
    auto: true,
    steps: [
      {
        route: '/system/user',
        target: 'user-search',
        title: '先筛出目标用户',
        desc: '用户多的时候先在这里按用户名、姓名或手机号收窄范围，再操作表格。',
        placement: 'bottom',
        permission: 'users:view',
      },
      {
        route: '/system/user',
        target: 'user-create',
        title: '新人从这里建',
        desc: '点「新增用户」填账号、姓名与部门；留空密码时默认初始密码为 123456。',
        placement: 'bottom',
        permission: 'users:create',
      },
      {
        route: '/system/user',
        target: 'user-table',
        title: '日常维护都在这一张表',
        desc: '每行的编辑、重置密码、启停用与删除都在最右侧操作列；删除不可恢复。',
        placement: 'top',
        permission: 'users:view',
      },
    ],
  },
]
