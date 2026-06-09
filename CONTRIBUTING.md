# 贡献指南

感谢你对本项目的关注！

## 如何贡献

1. Fork 本仓库
2. 创建你的特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交你的更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 提交 Pull Request

## 代码规范

### Go代码

遵循 [Uber Go Style Guide](https://github.com/uber-go/guide)

```bash
# 格式化代码
go fmt ./...

# 静态检查
golangci-lint run
```

### Python代码

遵循 PEP 8

```bash
# 格式化代码
black .

# 类型检查
mypy app/
```

### TypeScript代码

```bash
# 格式化代码
npm run lint --fix

# 类型检查
npm run type-check
```

## 提交信息规范

使用语义化提交信息:

- `feat:` 新功能
- `fix:` 修复bug
- `docs:` 文档更新
- `style:` 代码格式调整
- `refactor:` 重构
- `test:` 测试相关
- `chore:` 构建/工具链更新

示例:
```
feat: 添加商品推荐API
fix: 修复订单状态更新bug
docs: 更新API文档
```

## 测试

提交PR前请确保:

- [ ] 所有测试通过
- [ ] 新功能有对应的测试用例
- [ ] 测试覆盖率不低于60%

```bash
# Go测试
cd backend/go-service
go test ./... -v -cover

# Python测试
cd backend/ai-service
pytest tests/ -v --cov

# 前端测试
cd frontend
npm run test
```

## 问题反馈

如果你发现了bug或有功能建议，请创建一个Issue，并包含:

- 问题描述
- 复现步骤
- 期望行为
- 截图(如果适用)
- 环境信息(OS、Go/Node版本等)

## License

提交贡献即表示你同意你的代码使用MIT许可证。
