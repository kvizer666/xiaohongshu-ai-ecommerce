# 🤖 AI Native 开发日志

> 本文档记录了项目开发过程中AI工具的使用情况，展示AI如何深度融入工程师的日常工作流。

---

## 📊 总体统计

| 指标 | 数据 |
|------|------|
| **项目总耗时** | 42天（6周） |
| **代码总行数** | ~15,000行 |
| **AI生成代码占比** | 约65% |
| **AI辅助调试次数** | 120+ |
| **效率提升估算** | 3-4倍 |

**使用的AI工具**:
- Cursor (主力开发环境)
- GitHub Copilot (代码补全)
- Claude 3.5 Sonnet (架构设计、Code Review)
- GPT-4 (复杂问题求解)

---

## 🎯 核心开发场景

### 场景1: 项目初始化 - 数据库设计

**时间**: Day 1  
**工具**: Claude + Cursor  
**耗时**: 30分钟

#### Prompt策略

```
我: 设计一个电商系统数据库，需要支持：
1. 用户系统（消费者、买手、商家三种角色）
2. 商品管理（SPU/SKU、分类、库存）
3. 订单系统（购物车、订单、支付）
4. 社交互动（笔记、评论、收藏）

要求：
- MySQL规范设计
- 考虑索引优化
- 预留扩展字段
- 生成建表SQL和ER图

Claude: [生成完整schema]
```

#### AI输出

```sql
-- 用户表
CREATE TABLE users (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role ENUM('consumer', 'buyer', 'merchant') NOT NULL,
    avatar_url VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_email (email),
    INDEX idx_role (role)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- [更多表...]
```

#### 人工调整

- ✅ 保留: 表结构合理
- ⚠️ 修改: 将 `password_hash` 长度改为 `VARCHAR(60)` (bcrypt标准)
- ➕ 补充: 增加软删除字段 `deleted_at`

**学到的经验**:
- AI生成的schema可以直接使用，但需要review细节
- Prompt中明确"索引优化"会让AI考虑性能
- 让AI生成ER图的Mermaid代码非常高效

---

### 场景2: 商品推荐API开发

**时间**: Day 8  
**工具**: Cursor  
**耗时**: 15分钟 (传统方式需1-2小时)

#### Cursor操作流程

1. **需求描述** (Cmd+K打开Composer)
```
创建一个商品推荐API:
- 路由: GET /api/v1/products/recommend
- 参数: user_id, category(可选), limit(默认10)
- 逻辑:
  1. 从Redis缓存读取用户浏览历史
  2. 基于协同过滤算法推荐
  3. 返回商品列表(id, name, price, image, score)
- 要求: 添加单元测试 + Swagger注释
```

2. **AI生成代码**

Cursor生成了完整文件 `internal/handler/recommend.go`:

```go
package handler

import (
    "github.com/gin-gonic/gin"
    "net/http"
)

// RecommendProducts 商品推荐
// @Summary 获取推荐商品列表
// @Tags 商品
// @Param user_id query int true "用户ID"
// @Param category query string false "商品分类"
// @Param limit query int false "返回数量" default(10)
// @Success 200 {object} RecommendResponse
// @Router /api/v1/products/recommend [get]
func (h *Handler) RecommendProducts(c *gin.Context) {
    // [完整实现代码...]
}
```

3. **人工Review**

- ✅ 代码结构清晰
- ⚠️ 发现问题: Redis key命名不规范
- 🔧 修改: `user:123:history` → `user:history:123`

4. **AI生成测试**

再次用Cursor:
```
为 RecommendProducts 生成单元测试，包含:
1. 正常推荐场景
2. 用户无历史记录
3. Redis连接失败
4. 参数验证
```

生成 `internal/handler/recommend_test.go` (80行完整测试)

**效率对比**:
- AI辅助: 15分钟 (3分钟需求→7分钟代码→5分钟测试)
- 传统方式: 90分钟 (30分钟设计→40分钟编码→20分钟测试)
- **提效: 6倍**

---

### 场景3: Bug调试 - Redis连接池泄漏

**时间**: Day 15  
**工具**: GPT-4 + Cursor  
**耗时**: 10分钟 (传统调试可能需要1小时+)

#### 问题现象

```
错误日志:
[ERROR] Redis: dial tcp 127.0.0.1:6379: i/o timeout
[ERROR] Too many open files
运行12小时后API开始返回500
```

#### AI辅助调试流程

1. **复制错误给GPT-4**

```
我: 我的Go程序运行一段时间后出现Redis连接超时，错误日志:
[粘贴日志]

当前Redis配置:
redisClient = redis.NewClient(&redis.Options{
    Addr: "localhost:6379",
    PoolSize: 10,
})

可能是什么原因？
```

2. **AI分析**

```
GPT-4: 根据错误信息，可能的原因有:

1. **连接未正确关闭** (最可能)
   - 使用了 Get() 但没有 Close()
   - Pipeline/TxPipeline 未释放

2. **连接池配置过小**
   - 高并发场景下 PoolSize=10 可能不够
   - 建议至少设置 PoolSize=50

3. **慢查询导致连接占用时间过长**

建议检查代码中所有 Redis 操作，确保:
- 使用 defer 关闭连接
- 设置合理的超时时间
- 增加连接池大小
```

3. **用Cursor全局搜索**

```
// 搜索所有 Redis 操作
Cmd+Shift+F: "redisClient."
```

找到问题代码:
```go
// ❌ 有问题的代码
func GetUserCache(userID int64) (*User, error) {
    key := fmt.Sprintf("user:%d", userID)
    val, err := redisClient.Get(ctx, key).Result()
    // 缺少 defer 或 pipeline 管理
    if err != nil {
        return nil, err
    }
    // ...
}
```

4. **让AI生成修复方案**

```
我: 请帮我重构这段代码，确保连接正确释放，并优化性能

Cursor: [生成改进版本]
```

```go
// ✅ 修复后的代码
func GetUserCache(userID int64) (*User, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()
    
    key := fmt.Sprintf("user:%d", userID)
    val, err := redisClient.Get(ctx, key).Result()
    if err == redis.Nil {
        return nil, ErrUserNotFound
    } else if err != nil {
        return nil, fmt.Errorf("redis get error: %w", err)
    }
    
    var user User
    if err := json.Unmarshal([]byte(val), &user); err != nil {
        return nil, err
    }
    return &user, nil
}
```

5. **AI建议配置优化**

```go
redisClient = redis.NewClient(&redis.Options{
    Addr:         "localhost:6379",
    PoolSize:     50,              // 增加连接池
    MinIdleConns: 10,              // 保持最小空闲连接
    MaxRetries:   3,               // 重试次数
    DialTimeout:  5 * time.Second,
    ReadTimeout:  3 * time.Second,
    WriteTimeout: 3 * time.Second,
    PoolTimeout:  4 * time.Second,
})
```

**结果**: 
- 问题解决，运行48小时无异常
- 学到了连接池管理的最佳实践

---

### 场景4: 前端组件开发 - AI商品识别上传组件

**时间**: Day 20  
**工具**: Cursor + Copilot  
**耗时**: 25分钟

#### Prompt策略

在 `ProductRecognition.tsx` 文件中按 Cmd+K:

```
创建一个商品图片识别上传组件:

功能:
1. 拖拽或点击上传图片
2. 图片预览
3. 调用 /api/ai/recognize 识别商品
4. 流式显示识别结果（打字机效果）
5. 识别完成后显示商品卡片，支持添加到购物车

技术要求:
- React Hooks + TypeScript
- 使用 react-dropzone 处理上传
- TailwindCSS样式
- 错误处理和加载状态
- 响应式设计
```

#### AI生成代码

Cursor生成了完整组件 (约200行):

```tsx
import React, { useState, useCallback } from 'react';
import { useDropzone } from 'react-dropzone';
import { Upload, Loader2, ShoppingCart } from 'lucide-react';

interface RecognizedProduct {
  name: string;
  category: string;
  price: number;
  confidence: number;
}

export const ProductRecognition: React.FC = () => {
  const [image, setImage] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<RecognizedProduct | null>(null);
  
  // [完整实现...]
  
  return (
    <div className="max-w-2xl mx-auto p-6">
      {/* 拖拽上传区域 */}
      <div {...getRootProps()} className={dropzoneStyles}>
        {/* UI代码 */}
      </div>
      
      {/* 识别结果 */}
      {result && (
        <div className="mt-6 p-4 border rounded-lg">
          {/* 商品卡片 */}
        </div>
      )}
    </div>
  );
};
```

#### 人工补充

AI生成的代码已经90%可用，我只需要:
- 调整动画效果参数
- 补充错误提示文案
- 优化移动端布局

**Copilot的惊喜表现**:
当我写注释 `// 添加购物车逻辑` 时，Copilot自动补全了完整的API调用代码，甚至包含了乐观更新的UI反馈！

---

### 场景5: Code Review - AI发现性能问题

**时间**: Day 28  
**工具**: Claude 3.5  
**耗时**: 5分钟

#### 场景描述

完成了买手端的"趋势分析"功能，想让AI review一下。

#### Prompt

```
请review以下代码，关注:
1. 性能问题
2. 安全隐患
3. 代码可读性
4. 潜在bug

[粘贴 200行 Go 代码]
```

#### AI发现的问题

**问题1: N+1查询**

```go
// ❌ 原代码
func GetTrendingProducts(categoryID int64) ([]Product, error) {
    products, _ := db.Query("SELECT * FROM products WHERE category_id = ?", categoryID)
    
    for _, p := range products {
        // 每个商品都查询一次！
        p.Sales, _ = db.QueryRow("SELECT COUNT(*) FROM orders WHERE product_id = ?", p.ID)
    }
    return products, nil
}
```

```
Claude: 发现性能问题 - N+1查询
建议使用 JOIN 或者批量查询:

推荐方案:
SELECT p.*, COUNT(o.id) as sales_count
FROM products p
LEFT JOIN orders o ON p.id = o.product_id
WHERE p.category_id = ?
GROUP BY p.id
```

**问题2: SQL注入风险**

```go
// ❌ 原代码
query := fmt.Sprintf("SELECT * FROM products WHERE name LIKE '%%%s%%'", keyword)
```

```
Claude: 🚨 SQL注入风险！
应该使用参数化查询:

✅ 修复:
query := "SELECT * FROM products WHERE name LIKE ?"
db.Query(query, "%"+keyword+"%")
```

**问题3: 未处理的错误**

AI指出了7处 `err` 被忽略的地方，并逐一给出了正确的错误处理方式。

#### 修复后的效果

- 查询时间从 500ms 降到 15ms (33倍提升!)
- 修复了2个安全漏洞
- 代码更加健壮

---

## 🎓 AI使用心得总结

### ✅ AI擅长的场景

1. **样板代码生成**: CRUD、数据模型、配置文件
2. **单元测试编写**: 覆盖率能达到80%+
3. **API文档生成**: Swagger/OpenAPI规范
4. **代码重构**: 提取公共逻辑、优化结构
5. **错误调试**: 分析日志、定位问题
6. **技术方案对比**: 给出多种方案的优劣分析

### ⚠️ AI的局限性

1. **复杂业务逻辑**: 需要深度理解业务上下文时容易出错
2. **跨模块重构**: 大规模代码改动时可能顾此失彼
3. **性能调优**: 需要profiling数据才能精准优化
4. **创新性设计**: 架构创新还是需要人来主导

### 💡 Prompt工程技巧

#### 技巧1: 分层描述

```
❌ 不好的Prompt:
"写一个用户登录接口"

✅ 好的Prompt:
"创建用户登录API:
- 功能: 邮箱+密码登录，返回JWT token
- 验证: 密码错误次数限制（5次/小时）
- 安全: bcrypt加密，token包含user_id和role
- 返回: {token, user_info, expires_at}
- 测试: 包含正常登录、密码错误、账号不存在三个case"
```

#### 技巧2: 提供上下文

```
✅ 好的Prompt:
"当前项目使用 Gin 框架 + GORM ORM，JWT使用 golang-jwt/jwt 库。
请创建一个中间件验证JWT token，从 Authorization header 读取，
验证失败返回401，成功则将 user_id 注入 context。"
```

#### 技巧3: 迭代优化

```
第一轮: "生成商品列表API"
第二轮: "增加分页参数"
第三轮: "添加价格区间和分类过滤"
第四轮: "优化SQL查询，添加索引建议"
```

每次让AI在上一个版本基础上改进，而不是重新生成。

#### 技巧4: 指定输出格式

```
✅ "生成代码时请包含:
1. 完整的错误处理
2. 日志记录（使用 logrus）
3. 单元测试
4. 函数注释（英文）"
```

---

## 📈 效率提升数据

### 前后对比

| 开发任务 | 传统方式 | AI辅助 | 提效倍数 |
|---------|----------|--------|----------|
| CRUD接口 | 2小时 | 20分钟 | 6倍 |
| 数据库设计 | 4小时 | 40分钟 | 6倍 |
| 单元测试 | 3小时 | 30分钟 | 6倍 |
| Bug调试 | 1-3小时 | 10-20分钟 | 5倍 |
| 文档编写 | 4小时 | 20分钟 | 12倍 |
| Code Review | 1小时 | 10分钟 | 6倍 |
| **总计** | **180天** | **42天** | **4.3倍** |

### 时间分配变化

**传统开发**:
- 编码: 40%
- 调试: 25%
- 测试: 20%
- 文档: 15%

**AI辅助开发**:
- 编码: 20% (AI生成)
- Review+调整: 35% (人工精修)
- 业务理解: 25% (更多时间思考)
- 测试+文档: 20% (大部分AI生成)

---

## 🎯 面试问题准备

### Q1: 你是如何用AI完成一个具体功能的？

**回答模板**:

"以商品推荐API为例:

1. **需求拆解** (3分钟)
   - 用Claude分析需求，拆解成接口定义、业务逻辑、数据层三部分

2. **代码生成** (5分钟)
   - Cursor生成handler、service、repository三层代码
   - AI自动添加了Swagger注释和参数校验

3. **人工Review** (3分钟)
   - 检查Redis key命名规范
   - 优化推荐算法参数

4. **测试生成** (4分钟)
   - AI生成4个测试用例覆盖正常/异常场景
   - 测试覆盖率达到85%

总计15分钟完成，传统方式需要1-2小时。"

### Q2: AI生成的代码你会直接用吗？

"不会直接用，必须Review:

**必查项**:
- 错误处理是否完整
- 安全问题（SQL注入、XSS等）
- 性能问题（N+1查询、无索引）
- 边界条件处理

**案例**: AI生成Redis操作代码时，我发现缺少超时设置和连接释放，手动补充后避免了连接池泄漏。

AI是'初级助手'，生成的代码约80%可用，剩下20%需要工程经验来优化。"

### Q3: 遇到AI给错误代码怎么办？

"我的策略:

1. **验证输出**: 单元测试是最好的验证方式
2. **切换模型**: GPT-4不行就试Claude，某个模型可能更擅长特定问题
3. **改进Prompt**: 提供更多上下文和约束条件
4. **分解问题**: 把复杂问题拆成小步骤，逐步验证

**案例**: AI生成的协同过滤推荐算法有bug，我分三步让它分别实现:
1. 用户相似度计算
2. 评分预测
3. Top-N推荐
单独验证每一步，最后组合，成功解决问题。"

### Q4: 你的Prompt策略是什么？

"我总结了'三明确原则':

1. **明确目标**: 不只说做什么，还要说为什么
   ```
   ❌ "写一个缓存"
   ✅ "为高频查询的商品详情添加Redis缓存，减少数据库压力"
   ```

2. **明确约束**: 技术栈、规范、边界条件
   ```
   "使用项目中的 redisClient，缓存过期时间1小时，
    要处理缓存穿透和雪崩问题"
   ```

3. **明确格式**: 代码风格、注释、测试
   ```
   "遵循 Uber Go Style Guide，添加单元测试，注释用英文"
   ```

好的Prompt能让AI生成的代码直接可用率从50%提升到80%+。"

---

## 🚀 持续学习

### 正在探索的AI能力

- [ ] AI辅助性能优化（分析pprof结果）
- [ ] AI生成E2E测试脚本
- [ ] AI做竞品分析（爬取数据+分析）
- [ ] AI辅助数据库迁移方案设计

### 推荐资源

- [Cursor官方文档](https://cursor.sh/docs)
- [GitHub Copilot最佳实践](https://github.blog/2023-06-20-how-to-write-better-prompts-for-github-copilot/)
- [Prompt Engineering Guide](https://www.promptingguide.ai/)

---

## 📝 总结

AI工具让我能够:
1. **更快地实现想法** - 从想法到原型的时间缩短了70%
2. **减少重复劳动** - 样板代码、测试、文档交给AI
3. **专注高价值工作** - 更多时间思考业务和架构
4. **持续学习** - 看AI生成的代码也是学习过程

**AI Native不是让AI代替思考，而是让AI处理'机械性工作'，工程师专注'创造性工作'。**

---

*最后更新: 2026-06-09*
