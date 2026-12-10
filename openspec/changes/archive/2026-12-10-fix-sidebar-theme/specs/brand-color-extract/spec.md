## ADDED Requirements

### Requirement: 侧边栏 MUST 跟随品牌深色阶

桌面端侧边栏底色 MUST 取自注入的品牌深色变量 `--brand-to`（fallback `#0d3b8c`），MUST NOT 使用固定深色 `#001529`。

选中项 MUST 同时有可辨认的视觉标记与主色关系：文字保持白色、底色为半透明白、左侧 3px 竖条取 `--el-color-primary`。hover 底色 MUST 为半透明白，不得沿用 Element Plus 默认的浅蓝 `#ecf5ff`（在深色底上会闪白）。

#### Scenario: 换 logo 后侧边栏同步变色

- **WHEN** 上传新 logo 并刷新页面，品牌色被重新提取
- **THEN** 侧边栏底色随 `--brand-to` 变化，不再是固定死黑；选中项竖条随 `--el-color-primary` 变化

#### Scenario: 无品牌色时侧边栏回退

- **WHEN** logo 缺失或提取失败，主题回退默认 `#1f6feb` / `#0d3b8c`
- **THEN** 侧边栏为默认主题派生的 `--brand-to`（`#164ea5`），与内容区主色 `#1f6feb` 同源

#### Scenario: 护栏拦住回退

- **WHEN** 有人把侧边栏底色改回 `#001529` 或去掉 `--brand-to`
- **THEN** `make smoke-theme` 失败并指出原因
