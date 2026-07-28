# GPUPulse（GPU 雷达）

[![macOS 14+](https://img.shields.io/badge/macOS-14%2B-111111?logo=apple)](https://www.apple.com/macos/)
[![Swift 5.9+](https://img.shields.io/badge/Swift-5.9%2B-F05138?logo=swift&logoColor=white)](https://www.swift.org/)
[![License: MIT](https://img.shields.io/badge/License-MIT-3DA639.svg)](LICENSE)

GPUPulse 是一个原生 macOS 菜单栏小工具。点击顶部的 `GPU 空闲数/总数`，即可同时查看多台 SSH 服务器上每张 NVIDIA GPU 的状态，不再需要逐台登录执行 `nvidia-smi`。

它不会预置任何服务器，也不会把开发者的服务器信息放进应用。首次启动后，只需添加你自己 `~/.ssh/config` 中的 `Host` 别名。

<p align="center">
  <img src="docs/images/gpupulse-overview.jpg" width="420" alt="GPUPulse 菜单栏 GPU 监控界面">
  <br>
  <sub>界面展示使用模拟服务器数据</sub>
</p>

## 功能

- 在菜单栏直接显示空闲 GPU 数量；
- 同时刷新多台 SSH 服务器，单台失败不会阻塞其他服务器；
- 显示利用率、显存、温度和功耗；
- 悬停查看计算进程的用户、名称和 PID；
- 15 秒、30 秒、1 分钟或 2 分钟自动刷新；
- 原生 SwiftUI 界面，macOS 26 使用 Liquid Glass，旧系统自动回退到系统材质；
- 不保存 SSH 密码、私钥或服务器 IP。

## 状态判定

| 颜色 | 状态 | 含义 |
| --- | --- | --- |
| 绿色 | 空闲 | 利用率低、显存占用低，且没有计算进程 |
| 橙色 | 已占用 | 利用率可能为 0，但已有进程或显存被明显占用 |
| 红色 | 运行中 | GPU 利用率达到 10% 或以上 |

## 使用要求

- macOS 14 或更高版本；
- 远端服务器已安装 NVIDIA 驱动，且可执行 `nvidia-smi`；
- 已在 `~/.ssh/config` 中配置服务器；
- 已配置 SSH 公钥免密登录；
- 已在 Terminal 中确认过主机指纹。

GPUPulse 以 `BatchMode=yes` 调用系统自带的 `/usr/bin/ssh`，不会弹出密码输入框，也不会绕过 SSH 主机校验。单台连接超过 9 秒会显示超时。

## 安装

1. 从 [Releases](https://github.com/FlyoungOvO/GPUPulse/releases) 下载最新的 Apple Silicon 安装包；
2. 解压后把 `GPUPulse.app` 拖入“应用程序”；
3. 启动应用，在设置中添加 SSH `Host` 别名。

当前公开安装包采用临时签名，尚未经过 Apple notarization。若 Gatekeeper 首次阻止启动，请在 Finder 中右键应用并选择“打开”。从源码构建不受此分发限制。

若希望登录后自动启动，可将应用加入“系统设置 → 通用 → 登录项”。

## 从源码构建

构建需要带 macOS 26 SDK 的 Xcode Command Line Tools。克隆仓库后运行：

```bash
git clone https://github.com/FlyoungOvO/GPUPulse.git
cd GPUPulse
./script/build_and_run.sh
```

生成的应用位于 `dist/GPUPulse.app`。其他常用命令：

```bash
# 构建并确认应用可以启动
./script/build_and_run.sh --verify

# 运行零第三方依赖的核心检查
swift run GPUPulseCoreChecks

# 构建 Release 版本
CONFIGURATION=release ./script/build_and_run.sh
```

## 隐私与安全

- 默认服务器列表为空；
- 服务器别名与刷新间隔只保存在当前 Mac 的 `UserDefaults`；
- 配置不会写入 `.app`，也不会随安装包或源码分发；
- SSH 认证完全交给 macOS 的 OpenSSH 和用户已有的配置；
- 输入的主机名经过白名单校验，不能注入 SSH 参数或 Shell 片段；
- 远端只执行只读查询：`nvidia-smi` 与 `ps`。

## 项目结构

```text
Sources/
├── GPUPulse/             # 菜单栏应用、视图、状态与 SSH 服务
├── GPUPulseCore/         # 数据模型、主机校验与 nvidia-smi 解析
└── GPUPulseCoreChecks/   # 无第三方依赖的核心检查器
```

欢迎通过 Issue 报告问题或提出建议。提交代码前请阅读 [CONTRIBUTING.md](CONTRIBUTING.md)。

## License

[MIT](LICENSE) © 2026 Feiyang Duan
