# 系统架构设计文档

## 1. 架构概览

本项目采用**微服务架构**，前后端分离，AI服务独立部署。

```
┌─────────────────────────────────────────────────────┐
│                   Client Layer                       │
│  ┌─────────────┐  ┌──────────┐  ┌────────────────┐ │
│  │ Consumer UI │  │ Buyer UI │  │ Merchant UI    │ │
│  │   React     │  │  React   │  │   React        │ │
│  └──────┬──────┘  └─────┬────┘  └────────┬───────┘ │
└─────────┼───────────────┼─────────────────┼─────────┘
          │               │                 │
          └───────────────┼─────────────────┘
                          │
┌─────────────────────────┼─────────────────────────────┐
│                    API Gateway (Nginx)                 │
└─────────────────────────┬─────────────────────────────┘
                          │
          ┌───────────────┴──────────────┐
          │                              │
┌─────────▼─────────┐         ┌─────────▼──────────────┐
│   Go Service      │         │   Python AI Service    │
│   (Port 8080)     │────────▶│   (Port 8001)          │
│                   │         │                        │
│ • User Management │         │ • Chat Bot             │
│ • Product CRUD    │         │ • Image Recognition    │
│ • Order System    │         │ • Recommendation       │
│ • Authentication  │         │ • Trend Analysis       │
└──────────┬────────┘         └────────────────────────┘
           │
           │
┌──────────▼──────────────────────────────────────────┐
│                Data Layer                            │
│  ┌────────┐   ┌────────┐   ┌─────────┐            │
│  │ MySQL  │   │ Redis  │   │  MinIO  │            │
│  │ 主数据  │   │ 缓存    │   │ 对象存储 │            │
│  └────────┘   └────────┘   └─────────┘            │
└────────────────────────────────────────────────────┘
```

## 2. 技术选型

### 后端 - Go Service

**选择原因**:
- 高性能: Go的并发模型适合高并发场景
- 类型安全: 静态类型减少运行时错误
- 部署简单: 单一可执行文件，无依赖

**框架**: Gin
- 轻量高效
- 中间件生态成熟
- 适合RESTful API

**ORM**: GORM
- Go生态最成熟的ORM
- 支持自动迁移
- 良好的关联查询支持

### 后端 - Python AI Service

**选择原因**:
- AI生态成熟: 丰富的ML/AI库
- 快速迭代: 适合AI模型实验
- 社区活跃: 大量预训练模型可用

**框架**: FastAPI
- 自动生成OpenAPI文档
- 异步支持
- 类型提示和数据验证

**AI库**:
- OpenAI: GPT-4 / GPT-4V
- LangChain: AI应用框架
- Sentence Transformers: 文本嵌入

### 前端 - React

**选择原因**:
- 组件化开发
- 生态成熟
- 团队熟悉度高

**技术栈**:
- React 18 + TypeScript
- Vite: 快速开发服务器
- TailwindCSS: 实用优先的CSS框架
- Zustand: 轻量级状态管理
- TanStack Query: 数据获取和缓存

## 3. 数据流设计

### 用户注册/登录流程

```
User ─┐
      │ 1. POST /api/v1/auth/register
      ▼
┌───────────────┐
│  Go Service   │
│               │
│ 2. Hash pwd   │
│ 3. Save to DB │
│ 4. Gen JWT    │
└───────┬───────┘
        │ 5. Return token
        ▼
    User (logged in)
```

### AI商品推荐流程

```
User ─┐
      │ 1. GET /api/v1/products/recommend?user_id=123
      ▼
┌────────────────┐
│  Go Service    │
│                │
│ 2. Check cache │───── Redis hit ─────▶ Return cached
│                │
│ 3. Cache miss  │
└────────┬───────┘
         │ 4. Call AI service
         ▼
┌────────────────────┐
│  Python AI Service │
│                    │
│ 5. Load user prefs │
│ 6. Compute scores  │
│ 7. Return top-N    │
└─────────┬──────────┘
          │ 8. Products
          ▼
┌─────────────────┐
│  Go Service     │
│                 │
│ 9. Cache result │───▶ Redis
│ 10. Return      │
└────────┬────────┘
         │
         ▼
      User
```

## 4. 缓存策略

### Redis使用场景

| 数据类型 | Key格式 | TTL | 说明 |
|---------|---------|-----|------|
| 用户信息 | `user:{id}` | 1h | 减少DB查询 |
| 商品详情 | `product:{id}` | 1h | 热门商品缓存 |
| 推荐结果 | `recommend:{user_id}:{category}` | 10min | 推荐结果缓存 |
| 浏览历史 | `history:{user_id}` | 7d | 用于推荐算法 |
| 热搜词 | `hot:keywords` | 1h | 搜索建议 |

### 缓存更新策略

- **Cache-Aside**: 读取时先查缓存，未命中则查DB并回写
- **Write-Through**: 写入时同步更新缓存和DB
- **Lazy Loading**: 按需加载，避免缓存预热压力

## 5. 安全设计

### 认证授权

- **JWT Token**: 无状态认证，适合分布式系统
- **Role-Based Access Control (RBAC)**: 三种角色权限隔离
  - Consumer: 浏览、购买
  - Buyer: 选品、推广
  - Merchant: 商品管理、数据分析

### 数据安全

- 密码使用 bcrypt 加密 (cost=10)
- 敏感信息不记录日志
- SQL参数化查询防止注入
- CORS配置限制跨域访问

## 6. 性能优化

### 数据库优化

```sql
-- 关键索引
CREATE INDEX idx_products_category ON products(category);
CREATE INDEX idx_products_merchant_id ON products(merchant_id);
CREATE INDEX idx_orders_user_id ON orders(user_id);
CREATE INDEX idx_orders_status ON orders(status);
```

### 查询优化

- 使用连接查询减少N+1问题
- 分页查询使用游标而非OFFSET
- 复杂统计查询异步执行

### 接口优化

- API响应时间 < 100ms (P95)
- 使用CDN加速静态资源
- 图片压缩和懒加载
- 接口并发限流 (每用户 100 req/min)

## 7. 监控告警

### 关键指标

- **QPS**: 每秒请求数
- **响应时间**: P50, P95, P99
- **错误率**: 4xx/5xx占比
- **资源使用**: CPU/内存/磁盘

### 日志规范

```go
// 统一日志格式
logger.Info("[%s] %s | %dms | %s",
    requestID,
    endpoint,
    duration,
    userID,
)
```

## 8. 扩展性设计

### 水平扩展

- Go Service: 无状态，可任意扩容
- Python AI Service: 队列+Worker模式
- Database: 主从复制 + 读写分离

### 垂直拆分

未来可拆分的独立服务:
- 用户服务
- 商品服务
- 订单服务
- AI服务
- 消息通知服务

## 9. 部署架构

### 开发环境

```
docker-compose up
```

### 生产环境 (Kubernetes)

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: go-service
spec:
  replicas: 3
  selector:
    matchLabels:
      app: go-service
  template:
    metadata:
      labels:
        app: go-service
    spec:
      containers:
      - name: go-service
        image: xhs/go-service:latest
        ports:
        - containerPort: 8080
        resources:
          requests:
            memory: "256Mi"
            cpu: "500m"
          limits:
            memory: "512Mi"
            cpu: "1000m"
```

## 10. AI功能实现细节

### 商品识别 (Image Recognition)

```python
# 使用 GPT-4 Vision
response = await openai.ChatCompletion.create(
    model="gpt-4-vision-preview",
    messages=[{
        "role": "user",
        "content": [
            {"type": "text", "text": "识别图片中的商品"},
            {"type": "image_url", "image_url": base64_image}
        ]
    }]
)
```

### 智能推荐 (Recommendation)

**算法**: Hybrid (协同过滤 + 内容推荐)

1. **协同过滤**: 基于用户行为相似度
   ```python
   similarity = cosine_similarity(user_vector, other_users)
   ```

2. **内容推荐**: 基于商品embedding相似度
   ```python
   product_embedding = model.encode(product_description)
   similar_products = vector_db.search(product_embedding, top_k=10)
   ```

3. **混合排序**: 加权综合两种推荐结果
   ```python
   final_score = 0.6 * collab_score + 0.4 * content_score
   ```

---

*文档最后更新: 2026-06-09*
