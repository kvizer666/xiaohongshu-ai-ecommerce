# API 接口文档

基础URL: `http://localhost:8080/api/v1`

## 认证

所有需要认证的接口都需要在请求头中包含JWT Token:

```
Authorization: Bearer <your_jwt_token>
```

---

## 用户相关

### 注册

```http
POST /auth/register
Content-Type: application/json

{
  "username": "testuser",
  "email": "test@example.com",
  "password": "password123",
  "role": "consumer"
}
```

**Response**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "expires_at": "2026-06-16T00:00:00Z",
    "user": {
      "id": 1,
      "username": "testuser",
      "email": "test@example.com",
      "role": "consumer"
    }
  }
}
```

### 登录

```http
POST /auth/login
Content-Type: application/json

{
  "email": "test@example.com",
  "password": "password123"
}
```

---

## 商品相关

### 获取商品列表

```http
GET /products?page=1&page_size=20&category=美妆&min_price=50&max_price=200
Authorization: Bearer <token>
```

**Query Parameters**:
- `page`: 页码 (default: 1)
- `page_size`: 每页数量 (default: 20)
- `category`: 分类筛选
- `min_price`: 最低价格
- `max_price`: 最高价格
- `keyword`: 搜索关键词
- `sort_by`: 排序字段 (created_at, price, sales, rating)
- `order`: 排序方向 (asc, desc)

**Response**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "items": [
      {
        "id": 1,
        "name": "夏季防晒衣",
        "description": "轻薄透气...",
        "category": "服饰",
        "price": 99.00,
        "orig_price": 159.00,
        "stock": 100,
        "sales": 520,
        "rating": 4.8,
        "image_urls": ["https://..."],
        "tags": ["防晒", "夏季"]
      }
    ],
    "total": 100,
    "page": 1,
    "page_size": 20
  }
}
```

### 获取商品详情

```http
GET /products/:id
Authorization: Bearer <token>
```

### 商品推荐

```http
GET /products/recommend?user_id=1&category=美妆&limit=10
Authorization: Bearer <token>
```

### AI智能搜索

```http
POST /products/search
Authorization: Bearer <token>
Content-Type: application/json

{
  "query": "适合夏天的防晒产品",
  "category": "美妆",
  "limit": 10
}
```

---

## 订单相关

### 创建订单

```http
POST /orders
Authorization: Bearer <token>
Content-Type: application/json

{
  "items": [
    {
      "product_id": 1,
      "quantity": 2
    }
  ],
  "ship_addr": "北京市朝阳区...",
  "remark": "请尽快发货"
}
```

### 获取订单列表

```http
GET /orders?page=1&page_size=20&status=pending
Authorization: Bearer <token>
```

### 取消订单

```http
PUT /orders/:id/cancel
Authorization: Bearer <token>
```

---

## 商家端接口 (需要 merchant 角色)

### 创建商品

```http
POST /merchant/products
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "新商品",
  "description": "商品描述",
  "category": "美妆",
  "price": 99.00,
  "orig_price": 159.00,
  "stock": 100,
  "image_urls": ["https://..."],
  "tags": ["标签1", "标签2"]
}
```

### 更新商品

```http
PUT /merchant/products/:id
Authorization: Bearer <token>
Content-Type: application/json

{
  "price": 89.00,
  "stock": 150
}
```

### 删除商品

```http
DELETE /merchant/products/:id
Authorization: Bearer <token>
```

### 获取商家数据分析

```http
GET /merchant/analytics
Authorization: Bearer <token>
```

**Response**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "total_products": 50,
    "total_sales": 1520,
    "total_revenue": 152000.00
  }
}
```

---

## 买手端接口 (需要 buyer 角色)

### 获取趋势分析

```http
GET /buyer/trends
Authorization: Bearer <token>
```

**Response**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "trending_products": [...],
    "categories": ["美妆", "服饰", "食品"]
  }
}
```

---

## AI服务接口

基础URL: `http://localhost:8001/api`

### AI对话

```http
POST /chat
Content-Type: application/json

{
  "messages": [
    {
      "role": "user",
      "content": "推荐适合油皮的面霜"
    }
  ],
  "user_id": 1,
  "context": {
    "browsing_history": ["商品1", "商品2"]
  }
}
```

**Response**:
```json
{
  "message": "根据您的肤质，我推荐...",
  "suggestions": [
    "查看详细信息",
    "对比其他产品"
  ],
  "products": [
    {
      "product_id": 10,
      "name": "清爽保湿面霜"
    }
  ]
}
```

### 图片识别

```http
POST /recognition/image
Content-Type: multipart/form-data

file: <image_file>
```

### 文本查询解析

```http
POST /recognition/text
Content-Type: application/json

{
  "text": "想买一件适合夏天穿的防晒衣"
}
```

**Response**:
```json
{
  "parsed_query": "夏季防晒衣",
  "categories": ["服饰", "防晒"],
  "attributes": {
    "season": "夏天",
    "purpose": "防晒"
  },
  "suggested_keywords": ["防晒衣", "夏季", "轻薄"]
}
```

### 商品推荐

```http
POST /recommend
Content-Type: application/json

{
  "user_id": 1,
  "category": "美妆",
  "limit": 10
}
```

### 趋势分析

```http
GET /recommend/trends
```

---

## 错误码

| Code | Message | 说明 |
|------|---------|------|
| 200 | success | 成功 |
| 400 | bad request | 请求参数错误 |
| 401 | unauthorized | 未认证 |
| 403 | forbidden | 无权限 |
| 404 | not found | 资源不存在 |
| 500 | internal server error | 服务器错误 |

---

*完整的Swagger文档请访问: http://localhost:8080/swagger/index.html*
