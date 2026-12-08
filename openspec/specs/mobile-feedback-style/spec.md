# mobile-feedback-style Specification

## Purpose

TBD - created by archiving change fix-mobile-vant-style. Update Purpose after archive.

## Requirements

### Requirement: 函数式提示组件必须带完整样式

移动端通过 `showToast` / `showConfirmDialog` 等函数式 API 弹出的提示 MUST 具备完整视觉样式（遮罩、卡片/背景、按钮、图标），不得因为按需引入而只渲染出裸文字。样式引入 MUST 与函数式调用点解耦，由入口统一保证。

#### Scenario: 登录过期弹窗
- **WHEN** 任意接口返回 401、移动端弹出「登录已过期，请重新登录」确认框
- **THEN** 弹窗有半透明遮罩、白色圆角卡片、标题与正文层级、取消/确认按钮样式，点击确认或取消都跳转 `/login`

#### Scenario: 操作提示 toast
- **WHEN** 请求报错或用户操作提示触发 `showToast`
- **THEN** toast 有深色圆角背景与白色文字，居中显示，不出现无背景裸文字

#### Scenario: 新增函数式 API
- **WHEN** 开发者新增 `showNotify` / `showImagePreview` 等函数式 API 调用
- **THEN** 同一处同步补上对应 `vant/es/<component>/style` 引入，样式检查不得回退
