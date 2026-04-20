.PHONY: all

all: run-api

# 运行 API 服务
# 直接启动服务，go run 会在运行时检查编译错误
run-api:
	@echo "启动 API 服务..."
	cd api && go run api.go

# 构建/更新 API 代码
# 根据 api_doc/*.api 文件生成或更新项目代码
#
# 重要说明：代码生成安全性
# ============================================
# 以下文件会被自动覆盖（标记为 "DO NOT EDIT"）：
# - api/internal/types/types.go          # 类型定义，从 API 文件生成
# - api/internal/handler/routes.go       # 路由注册，从 API 文件生成
#
# 以下文件不会被覆盖（标记为 "Safe to edit"），可以安全编辑：
# - api/api.go                           # 主入口文件，可添加自定义路由等
# - api/internal/handler/**/*.go        # 所有 handler 文件，可修改请求处理逻辑
# - api/internal/logic/**/*.go           # 所有 logic 文件，可编写业务逻辑
# - api/internal/config/config.go        # 配置文件结构
# - api/internal/svc/service_context.go  # 服务上下文，可添加数据库连接等
# - api/internal/model/models.go        # 数据模型定义
# - api/internal/utils/**/*.go           # 工具函数
#
# 因此，在 api.go 中添加的静态文件服务等手动代码不会被覆盖
# 所有业务逻辑代码（logic 层）也不会被覆盖
# ============================================
build-api:
	@echo "格式化 API 文件..."
	goctl api format --dir ./api/api_doc
	@echo "生成/更新 API 代码..."
	goctl api go --api ./api/api_doc/main.api --dir ./api --style go_zero
	@echo "代码生成完成！"
	@echo "注意：只有 types.go 和 routes.go 会被覆盖，其他文件保持不变"

