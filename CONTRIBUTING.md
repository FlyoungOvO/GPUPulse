# Contributing to GPUPulse

感谢你愿意改进 GPUPulse。Bug、兼容性问题和界面建议都可以通过 Issue 提交。

## 开发环境

- macOS 14 或更高版本；
- Go 1.27.3 或更高版本和 Xcode Command Line Tools；
- 一台可通过免密 SSH 访问、并安装了 `nvidia-smi` 的 NVIDIA GPU 服务器（仅集成测试需要）。

## 提交代码

1. Fork 仓库并从 `main` 创建分支；
2. 保持改动聚焦，不要提交真实服务器别名、IP、用户名、密钥或日志；
3. 运行核心检查：

   ```bash
   go test ./...
   ```

4. 验证应用可以构建和启动：

   ```bash
   ./script/build_and_run.sh --verify
   ```

5. 提交 Pull Request，并说明改动、验证方式和可见的 UI 变化。

## 代码原则

- 优先使用 macOS 系统能力，避免不必要的第三方依赖；
- SSH 查询必须保持非交互、只读，并设置明确超时；
- 菜单栏与详情面板须在浅色和深色外观中可读；
- 新的解析与状态判定逻辑应在对应的 Go 测试中添加覆盖。

提交贡献即表示你同意以项目的 [MIT License](LICENSE) 发布该贡献。
