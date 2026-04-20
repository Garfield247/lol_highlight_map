## LOL 名/冥场面地图 - 后端说明（Go-zero + goctl）

本目录用于存放后端代码，技术栈为：

- **框架**：go-zero
- **ORM**：Gorm
- **数据库**：MySQL（地址：`127.0.0.1:3306`，用户：`root`，密码：`admin123`）

### 目录规划

- `api/web/web.api`：前台展示页接口定义（`/api/web/...`）
- `api/admin/admin.api`：管理后台接口定义（`/api/admin/...`）
- `api/main.api`：聚合 `web.api` 和 `admin.api` 的入口文件，**统一用它来生成项目**
- 后续可以按 go-zero 约定再拆分 `internal/logic`、`internal/handler`、`internal/svc` 等子目录。

### 使用 goctl 一键生成项目骨架（通过 main.api）

1. 安装 goctl（如果本机还未安装）：

```bash
go install github.com/zeromicro/go-zero/tools/goctl@latest
```

2. 在项目根目录下执行（**一次性基于 main.api 生成完整服务**）：

```bash
cd /Users/garfield/Documents/lol_highlight_map/backend
goctl api go -api api/main.api -dir ./server --style go_zero
```

> 说明：
>
> - `api/main.api` 内部 `import "web/web.api"` 和 `import "admin/admin.api"`，会同时生成 `/api/web/...` 与 `/api/admin/...` 两组路由。
> - 已按照设计文档要求，`--style go_zero` 使用 go-zero 官方推荐风格。
> - 生成后会得到 `server/etc/*.yaml`、`server/internal/*` 等完整目录结构，你只需要补充 `logic` 层和 Gorm 相关的数据库访问即可，并在初始化时插入默认管理员 `admin/admin`。


