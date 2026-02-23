# 觅渔 Miyu - 智能钓鱼助手平台

觅渔（Miyu）是一个基于 Go 语言开发的智能钓鱼助手平台，集成了钓点信息、钓获记录、AI 分析等功能，为钓鱼爱好者提供全方位的垂钓服务。

## ✨ 功能特性

### 🎣 核心功能
- **钓点管理**：附近钓点查询、钓点详情、钓点评价
- **钓获记录**：钓获记录创建、查看、统计分析
- **用户系统**：微信登录、个人资料、收藏夹
- **攻略生成**：AI 智能生成钓点攻略
- **数据爬取**：自动爬取钓鱼论坛数据

### 🤖 AI 智能
- **内容分析**：使用 DeepSeek API 分析钓鱼帖子
- **攻略生成**：基于大数据智能生成钓点攻略
- **数据结构化**：自动提取钓鱼相关结构化信息

### 🗄️ 技术栈
- **后端**：Go 1.22, Gin, GORM, PostgreSQL with PostGIS
- **缓存**：Redis
- **消息队列**：RabbitMQ, Celery
- **爬虫**：Python Scrapy
- **容器化**：Docker, Docker Compose
- **AI**：DeepSeek API

## 📁 项目结构

```
miyu/
├── cmd/
│   └── server/                 # 应用入口
│       └── main.go
├── internal/
│   ├── config/                 # 配置管理
│   ├── models/                 # 数据模型
│   ├── repository/             # 数据访问层
│   ├── service/                # 业务逻辑层
│   ├── handler/                # HTTP 处理器
│   ├── middleware/             # 中间件
│   └── router/                 # 路由设置
├── migrations/                 # 数据库迁移
├── crawler/                    # Python 爬虫
│   ├── miyu_crawler/
│   └── ai_pipeline.py
├── tests/                      # 测试文件
├── docker-compose.yml          # 容器编排
├── Dockerfile                  # 镜像构建
├── Makefile                    # 构建脚本
├── deploy.sh                   # 部署脚本
└── README.md
```

## 🚀 快速开始

### 环境要求

- Go 1.22+
- Docker & Docker Compose
- PostgreSQL 16+ (with PostGIS)
- Redis 7+
- Python 3.9+ (爬虫功能)

### 1. 克隆项目

```bash
git clone <repository-url>
cd miyu
```

### 2. 环境配置

复制环境变量模板：

```bash
cp .env.example .env
```

编辑 `.env` 文件，配置必要的环境变量：

```env
# 数据库配置
DB_HOST=localhost
DB_PORT=5432
DB_NAME=miyu
DB_USER=postgres
DB_PASSWORD=password

# Redis 配置
REDIS_HOST=localhost
REDIS_PORT=6379

# JWT 配置
JWT_SECRET=your-jwt-secret

# 微信配置
WECHAT_APP_ID=your-wechat-app-id
WECHAT_APP_SECRET=your-wechat-app-secret

# DeepSeek API 配置
DEEPSEEK_API_KEY=your-deepseek-api-key
```

### 3. 一键部署

使用提供的部署脚本：

```bash
chmod +x deploy.sh
./deploy.sh
```

或者手动启动：

```bash
# 构建并启动所有服务
make docker-up-build

# 运行数据库迁移
make migrate

# 查看服务状态
make docker-status
```

### 4. 访问服务

- **API 服务**：http://localhost:8080
- **健康检查**：http://localhost:8080/api/v1/health
- **RabbitMQ 管理界面**：http://localhost:15672 (guest/guest)

## 📚 API 文档

### 认证接口

```http
POST /api/v1/auth/wechat-login
Content-Type: application/json

{
  "code": "微信登录code"
}
```

### 钓点接口

```http
# 获取附近钓点
GET /api/v1/spots/nearby?lat=30.5578&lng=114.3778&radius=5

# 搜索钓点
GET /api/v1/spots/search?keyword=东湖&city=420100

# 钓点详情
GET /api/v1/spots/1

# 钓点攻略
GET /api/v1/spots/1/guide

# 创建评价 (需要登录)
POST /api/v1/spots/1/review
Authorization: Bearer <token>
Content-Type: application/json

{
  "content": "这个钓点不错",
  "rating": 5
}
```

### 钓获记录接口

```http
# 创建钓获记录 (需要登录)
POST /api/v1/catches
Authorization: Bearer <token>
Content-Type: application/json

{
  "spot_id": 1,
  "fish_species": ["鲫鱼", "鲤鱼"],
  "fish_count": 5,
  "total_weight": 2.5,
  "catch_date": "2024-02-14T10:00:00Z",
  "notes": "今天收获不错"
}

# 获取我的钓获记录 (需要登录)
GET /api/v1/catches/mine?page=1&limit=10
Authorization: Bearer <token>
```

### 用户接口

```http
# 获取个人信息 (需要登录)
GET /api/v1/users/me
Authorization: Bearer <token>

# 更新个人信息 (需要登录)
PUT /api/v1/users/me
Authorization: Bearer <token>
Content-Type: application/json

{
  "nickname": "新昵称",
  "fishing_level": "中级"
}

# 收藏钓点 (需要登录)
POST /api/v1/users/favorites/1
Authorization: Bearer <token>

# 取消收藏 (需要登录)
DELETE /api/v1/users/favorites/1
Authorization: Bearer <token>
```

## 🧪 运行测试

```bash
# 运行所有测试
make test

# 运行指定测试
go test ./tests/spot_service_test.go -v

# 生成测试覆盖率报告
make test
open coverage.html
```

## 🔧 开发指南

### 本地开发

```bash
# 安装依赖
go mod tidy

# 启动开发环境
make dev

# 代码格式化
make fmt

# 代码检查
make lint

# 构建项目
make build
```

### 数据库操作

```bash
# 连接数据库
make db-connect

# 连接 Redis
make redis-connect

# 查看数据库迁移
ls migrations/
```

### 爬虫开发

```bash
# 进入爬虫目录
cd crawler/

# 安装 Python 依赖
pip install -r requirements.txt

# 运行爬虫
scrapy crawl fishing_forum

# 运行 AI 处理
python ai_pipeline.py
```

## 🐳 Docker 部署

### 构建镜像

```bash
docker build -t miyu-app .
```

### 使用 Docker Compose

```bash
# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f app

# 停止服务
docker-compose down

# 清理数据
docker-compose down -v
```

## 📊 监控与日志

### 服务监控

```bash
# 查看服务状态
make docker-status

# 查看应用日志
make docker-logs

# 查看系统资源使用
docker stats
```

### 日志配置

日志级别可以通过环境变量 `LOG_LEVEL` 配置：

- `debug`：调试信息
- `info`：一般信息  
- `warn`：警告信息
- `error`：错误信息

## 🔒 安全配置

### JWT 配置

```env
JWT_SECRET=your-very-secure-secret-key
JWT_EXPIRES_HOURS=72
```

### 数据库安全

```env
DB_SSL_MODE=require  # 生产环境启用 SSL
```

### CORS 配置

在 `internal/middleware/cors.go` 中配置跨域策略。

## 🚀 部署到生产环境

### 1. 环境准备

```bash
# 服务器配置
- CPU: 2 核以上
- 内存: 4GB 以上  
- 硬盘: 50GB 以上
- Docker & Docker Compose
```

### 2. 配置文件

更新生产环境的 `.env` 文件：

```env
GIN_MODE=release
LOG_LEVEL=info
DB_SSL_MODE=require
JWT_SECRET=production-secret-key
```

### 3. 部署

```bash
# 克隆代码
git clone <repository-url>
cd miyu

# 配置环境变量
cp .env.example .env
# 编辑 .env 文件

# 一键部署
./deploy.sh
```

## 🤝 贡献指南

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

### 代码规范

- 使用 `gofmt` 格式化代码
- 遵循 Go 语言命名规范
- 编写单元测试
- 添加适当的注释

## 📄 许可证

本项目采用 MIT 许可证。详见 [LICENSE](LICENSE) 文件。

## 📞 联系方式

- **项目维护者**：觅渔团队
- **邮箱**：contact@miyu-fishing.com
- **问题反馈**：[GitHub Issues](../../issues)

## 🙏 致谢

感谢所有为这个项目做出贡献的开发者和钓鱼爱好者！

---

**觅渔 Miyu** - 让钓鱼更智能，让生活更精彩！ 🎣