# 本地演示指南

## 当前环境状态

✅ Node.js 24.14.1 - 已安装  
✅ Python 3.13.9 - 已安装  
❌ Go - 未安装  
❌ Docker - 未安装  

## 快速查看前端UI

由于后端服务需要Go或Docker，我们先运行**纯前端演示**查看UI效果。

### 步骤1: 启动前端（已完成依赖安装）

```bash
cd /d/xiaohongshu-ai-ecommerce/frontend
npm run dev
```

### 步骤2: 访问应用

浏览器打开:
- 消费者端: http://localhost:3000/consumer
- 买手端: http://localhost:3000/buyer  
- 商家端: http://localhost:3000/merchant

### 当前功能

前端现在使用mock数据，可以看到：
- ✅ UI界面和布局
- ✅ 页面路由切换
- ✅ 基础交互效果
- ❌ 实际API调用（需要后端）
- ❌ AI功能（需要后端和API Key）

---

## 完整运行需要

要体验完整功能，需要以下任一方案：

### 方案1: 安装Docker（推荐）

1. 下载安装 [Docker Desktop](https://www.docker.com/products/docker-desktop/)
2. 启动Docker Desktop
3. 返回项目目录运行:
   ```bash
   cd /d/xiaohongshu-ai-ecommerce
   cp .env.example .env
   # 编辑.env填入OpenAI API Key（可选）
   docker-compose up -d
   ```

### 方案2: 安装Go

1. 下载安装 [Go 1.21+](https://golang.org/dl/)
2. 需要本地MySQL和Redis
3. 按照QUICK_START.md的"方式2"操作

---

## 项目特色展示

即使只看前端代码，也能展示你的能力：

### 1. 代码质量
- TypeScript类型安全
- React Hooks最佳实践  
- TailwindCSS组件化

### 2. 架构设计
- 三端分离（consumer/buyer/merchant）
- 清晰的目录结构
- 可复用的组件设计

### 3. AI Native理念
查看这些文件了解AI开发过程：
- `AI_DEVELOPMENT_LOG.md` - AI辅助开发记录
- `README.md` - 项目整体介绍
- `docs/ARCHITECTURE.md` - 架构设计思路

---

## GitHub展示建议

即使现在无法完整运行，也可以：

1. **推送代码到GitHub**
   ```bash
   cd /d/xiaohongshu-ai-ecommerce
   git init
   git add .
   git commit -m "feat: 初始化AI电商平台"
   git remote add origin <你的仓库地址>
   git push -u origin main
   ```

2. **添加演示视频/截图**
   - 录制前端UI演示
   - 截图关键页面
   - 添加到README.md

3. **补充说明**
   在README中说明:
   > "由于依赖OpenAI API和完整环境，建议查看代码和文档了解实现思路"

---

## 面试时的说法

"这个项目展示了我用AI工具快速构建全栈应用的能力：

- 完整的技术栈设计（Go + Python AI + React）
- 业务场景理解（电商三角色建模）  
- 工程化实践（Docker、API设计、文档）
- **AI Native开发方式**（详见AI_DEVELOPMENT_LOG.md）

虽然演示环境有限，但代码质量和架构设计完全可以体现我的能力。"
