# 记账小程序后端 (Ledger App)

基于 Go + Gin + GORM 构建的记账小程序后端服务。

## 技术栈

| 技术 | 版本 | 说明 |
|------|------|------|
| Go | 1.25 | 编程语言 |
| Gin | 1.12.0 | HTTP 框架 |
| GORM | 1.31.2 | ORM 框架 |
| MySQL | - | 数据库驱动 |
| JWT | v5 | 身份认证 |
| YAML | v3 | 配置文件解析 |

## 目录结构

```
ledger-app/
├── cmd/server/
│   └── main.go              # 程序入口
├── configs/
│   └── config.yaml          # 配置文件
├── internal/
│   ├── config/              # 配置加载
│   ├── response/            # 统一响应格式
│   ├── middleware/          # 中间件（JWT认证）
│   ├── router/              # 路由注册
│   ├── model/               # 数据模型 & 数据库连接
│   ├── repository/          # 数据访问层
│   ├── service/             # 业务逻辑层
│   └── handler/             # 控制器层
├── pkg/
│   └── jwt/                 # JWT 工具包
├── go.mod
└── go.sum
```

## 配置说明

编辑 `configs/config.yaml`：

```yaml
server:
  port: 8080                  # 服务端口
  mode: debug                 # 运行模式（debug/release）

database:
  host: 127.0.0.1            # 数据库地址
  port: 3306                  # 数据库端口
  username: root              # 数据库用户名
  password: root123           # 数据库密码
  database: ledger_app        # 数据库名
  charset: utf8mb4            # 字符集
  max_idle_conns: 10          # 最大空闲连接数
  max_open_conns: 100         # 最大连接数

jwt:
  secret: your-secret-key     # JWT密钥（生产环境请修改）
  expire_hours: 24            # Token过期时间（小时）
```

## 快速开始

### 前置条件

- Go 1.25+
- MySQL 5.7+

### 安装 & 运行

```bash
# 进入项目目录
cd ledger-app

# 下载依赖
go mod download

# 编译
go build -o ledger-app.exe ./cmd/server

# 运行
./ledger-app.exe
```

或直接运行：

```bash
go run ./cmd/server
```

### 验证

```bash
# 健康检查
curl http://localhost:8080/api/health
```

## 已实现模块

| 模块 | 状态 | 说明 |
|------|------|------|
| 配置加载 | ✅ | YAML 配置文件 |
| 数据库 | ✅ | GORM + MySQL，自动迁移 |
| 统一响应 | ✅ | 成功/错误/未授权 |
| JWT 认证 | ✅ | Token 生成/解析/中间件 |
| 数据模型 | ✅ | User / Category / Bill / Template / Budget |
| 分类管理 | ✅ | CRUD 接口 |

## API 路由

### 公共接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/health` | 健康检查 |

### 认证接口（需 Token）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/categories` | 获取分类列表 |
| GET | `/api/categories/:id` | 获取分类详情 |
| POST | `/api/categories` | 创建分类 |
| PUT | `/api/categories/:id` | 更新分类 |
| DELETE | `/api/categories/:id` | 删除分类 |

### 认证方式

在请求头中携带 Token：

```
Authorization: Bearer <your-token>
```

## 数据库表结构

启动时 GORM 会自动创建以下表：

- `users` - 用户表
- `categories` - 分类表
- `bills` - 账单表
- `templates` - 固定模板表
- `budgets` - 预算表

## 后续计划

- [ ] 用户注册/登录
- [ ] 账单 CRUD
- [ ] 固定模板管理
- [ ] 预算管理
- [ ] CRON 定时任务
