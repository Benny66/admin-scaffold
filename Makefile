# Base 脚手架统一入口：AI 只需记住 make <target>，无需记忆零散脚本路径。
# 目标：test / lint / smoke / gen / build / dev

.PHONY: test lint smoke smoke-guide smoke-list smoke-shared smoke-report smoke-dev smoke-mobile smoke-workbench smoke-demo smoke-theme sync-shared gen init build dev dev-backend dev-frontend dev-mp build-mp

# 后端全部测试（含 internal/guard 架构护栏）
test:
	cd backend && go test ./...

# 静态检查：后端 vet + 前端 ESLint + 移动端 ESLint + 小程序 ESLint
lint:
	cd backend && go vet ./...
	cd frontend && npm run lint
	cd mobile && npm run lint
	cd miniapp && npm run lint

# 冒烟：构建 → 启动 → 登录 → 命中受保护路由 → 断言 → 清理
smoke:
	backend/scripts/smoke.sh

# 引导内容表校验：frontend/src/guide/flows.js 的 route/target/permission 必须真实存在
smoke-guide:
	node scripts/smoke-guide.mjs

# 列表引擎校验：usePagedList 行为 + 已接入页面的脚本行数对比
smoke-list:
	node scripts/smoke-paged-list.mjs

# 三端共享工具层：源文件 → 各端 src/shared（生成文件禁止手改，guard 用 sha256 校验）
sync-shared:
	node scripts/sync-shared.mjs

# 共享工具层行为校验：金额/日期区间/手机号/枚举/请求工厂/导出
smoke-shared:
	node scripts/smoke-shared.mjs

# 报表展示件静态契约：MetricGrid 占位态、ChartBox 尺寸监听/销毁、echarts 单点引用与依赖登记
smoke-report:
	node scripts/smoke-report.mjs

# 开发服务器契约：冷启动后首访各菜单不得触发依赖重优化（否则整页刷新）
smoke-dev:
	node scripts/smoke-dev-no-reload.mjs

# 移动端函数式提示样式：用到 showToast/showConfirmDialog 就必须引入对应 vant style
smoke-mobile:
	node scripts/smoke-mobile-feedback.mjs
	node scripts/smoke-mobile-workbench.mjs

# 移动端工作台契约：三段式组件、快捷操作 to 必须有真实路由、权限码必须与后端种子一致
smoke-workbench:
	node scripts/smoke-mobile-workbench.mjs

# 演示模式：以 BASE_BACKEND_DEMO=true 起真实服务，验系统管理只读/字典可增不可删/密码禁改/登出可用
smoke-demo:
	bash scripts/smoke-demo-mode.sh

# 主题一致性：禁止裸写主色、校验 Vant 变量已派生、两端 colorExtract 字节一致
smoke-theme:
	node scripts/smoke-theme-consistency.mjs

# 生成新模块骨架（用法：make gen name=<模块名> [group=<分组 path>]）
#   - 不传 group：自建分组（path=<复数>，首叶子 path:''，URL 为 /<复数>）
#   - 传 group=<已存在分组 path>：把新模块注入该分组的 children（URL 为 /<group>/<复数>）
gen:
	@if [ -z "$(name)" ]; then \
		echo "用法: make gen name=<模块名>（如 make gen name=asset，可选 group=<分组>）"; \
		exit 1; \
	fi
	backend/scripts/gen-module.sh "$(name)" \
		$$([ -n "$(group)" ] && echo "group=$(group)")

# 一键初始化新项目（用法：make init name=<项目名> [module=...] [db_name=...] [issuer=...] [app_name=...]）
init:
	@if [ -z "$(name)" ]; then \
		echo "用法: make init name=<项目名>（如 make init name=my-system）"; \
		exit 1; \
	fi
	scripts/init.sh "$(name)" \
		$$([ -n "$(module)" ] && echo --module "$(module)") \
		$$([ -n "$(db_name)" ] && echo --db-name "$(db_name)") \
		$$([ -n "$(issuer)" ] && echo --issuer "$(issuer)") \
		$$([ -n "$(app_name)" ] && echo --app-name "$(app_name)") \
		$$([ -n "$(port)" ] && echo --port "$(port)")

# 多平台打包（用法：make package           = 本地平台
#              make package TARGET=--linux    = Linux amd64
#              make package TARGET=--windows  = Windows amd64）
package:
	scripts/package.sh $(TARGET)

# 构建后端
build:
	cd backend && go build ./...

# 开发：并行启动后端 + 前端（Ctrl-C 同时退出）
dev:
	$(MAKE) -j2 dev-backend dev-frontend

dev-backend:
	cd backend && go run main.go

dev-frontend:
	cd frontend && npm run dev

# 小程序 dev（需配合微信开发者工具打开 miniapp/dist/dev/mp-weixin/）
dev-mp:
	cd miniapp && npm run dev:mp-weixin

# 构建小程序 mp-weixin 产物
build-mp:
	cd miniapp && npm run build:mp-weixin
