# 🚀 快速启动指南

## 前置要求

确保你的环境已安装:
- [Docker](https://www.docker.com/) & Docker Compose
- [Go 1.21+](https://golang.org/) (本地开发)
- [Python 3.11+](https://www.python.org/) (本地开发)
- [Node.js 18+](https://nodejs.org/) (本地开发)

## 方式1: Docker 一键启动 (推荐)

### 步骤1: 配置环境变量

```bash
# 复制环境变量模板
cp .env.example .env

# 编辑 .env 文件，填入你的 API Keys
# OPENAI_API_KEY=sk-your-key-here
# ANTHROPIC_API_KEY=sk-ant-your-key-here
```

### 步骤2: 启动所有服务

```bash
# 构建并启动
docker-compose up -d

# 查看日志
docker-compose logs -f
```

### 步骤3: 初始化数据库

```bash
# 等待MySQL启动完成后执行
docker-compose exec mysql mysql -uroot -proot_password xiaohongshu_ecommerce < backend/go-service/scripts/schema.sql
```

### 步骤4: 访问应用

- **前端**: http://localhost:3000
  - 消费者端: http://localhost:3000/consumer
  - 买手端: http://localhost:3000/buyer
  - 商家端: http://localhost:3000/merchant
- **Go API**: http://localhost:8080
- **Python AI API**: http://localhost:8001
- **MinIO Console**: http://localhost:9001 (minioadmin / minioadmin123)

### 停止服务

```bash
docker-compose down

# 清理所有数据
docker-compose down -v
```

---

## 方式2: 本地开发模式

### 1. 启动基础设施

```bash
# 只启动MySQL、Redis、MinIO
docker-compose up -d mysql redis minio
```

### 2. 启动Go服务

```bash
cd backend/go-service

# 安装依赖
go mod download

# 复制配置文件
cp config.example.yaml config.yaml
# 编辑 config.yaml 修改数据库配置

# 初始化数据库
mysql -h127.0.0.1 -uroot -proot_password xiaohongshu_ecommerce < scripts/schema.sql

# 运行
go run cmd/main.go
```

### 3. 启动Python AI服务

```bash
cd backend/ai-service

# 创建虚拟环境
python -m venv venv
source venv/bin/activate  # Windows: venv\Scripts\activate

# 安装依赖
pip install -r requirements.txt

# 设置环境变量
export OPENAI_API_KEY=your-key-here

# 运行
uvicorn app.main:app --reload --port 8001
```

### 4. 启动前端

```bash
cd frontend

# 安装依赖
npm install

# 运行开发服务器
npm run dev
```

---

## 测试账号

数据库初始化后会创建以下测试账号:

| 角色 | 邮箱 | 密码 |
|------|------|------|
| 消费者 | consumer@example.com | password123 |
| 买手 | buyer@example.com | password123 |
| 商家 | merchant@example.com | password123 |

---

## 常见问题

### Q: Docker启动失败？

```bash
# 检查端口是否被占用
netstat -an | grep 3306
netstat -an | grep 6379
netstat -an | grep 8080

# 清理旧容器
docker-compose down -v
docker system prune -a
```

### Q: 前端无法连接后端？

检查 `frontend/.env` 配置:
```
REACT_APP_API_URL=http://localhost:8080/api/v1
```

### Q: AI服务报错？

确保设置了API Key:
```bash
export OPENAI_API_KEY=sk-...
# 或者在 .env 文件中配置
```

### Q: 数据库连接失败？

```bash
# 检查MySQL是否启动
docker-compose ps mysql

# 查看MySQL日志
docker-compose logs mysql

# 等待MySQL完全启动 (约30秒)
docker-compose exec mysql mysqladmin ping -h localhost
```

---

## 下一步

- 📖 阅读 [架构文档](./docs/ARCHITECTURE.md)
- 🔌 查看 [API文档](./docs/API.md)
- 🤖 了解 [AI开发日志](./AI_DEVELOPMENT_LOG.md)
- 🛠️ 贡献代码 [CONTRIBUTING.md](./CONTRIBUTING.md)

---

## 需要帮助？

- 提交 Issue: https://github.com/yourusername/xiaohongshu-ai-ecommerce/issues
- 邮件联系: your.email@example.com
