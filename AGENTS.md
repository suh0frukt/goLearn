хя# AGENTS.md

本文件向 DeepSeek Harness 描述本仓库的约定，代理在每次会话时自动读取。

## 项目结构
- packages/core：协议与纯逻辑
- packages/extension：VS Code 扩展宿主
- packages/webview-ui：React 面板

## 代码规范
- TypeScript 严格模式，禁止 any
- 提交信息使用 Conventional Commit

## 注意事项
- 修改后运行 pnpm typecheck && pnpm test
