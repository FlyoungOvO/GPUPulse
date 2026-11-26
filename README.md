# GPUPulse（GPU 雷达）

[![macOS 14+](https://img.shields.io/badge/macOS-14%2B-111111?logo=apple)](https://www.apple.com/macos/)
[![MyGo v0.10.0](https://img.shields.io/badge/MyGo-v0.10.0-007C60)](https://github.com/egoist/mygo/tree/v0.10.0)
[![License: MIT](https://img.shields.io/badge/License-MIT-3DA639.svg)](LICENSE)

GPUPulse 是一个原生 macOS 菜单栏小工具。点击菜单栏的脉冲图标，即可同时查看多台 SSH 服务器上每张 NVIDIA GPU 的状态，不再需要逐台登录执行 `nvidia-smi`。

它不会预置任何服务器，也不会把开发者的服务器信息放进应用。首次启动后，只需添加你自己 `~/.ssh/config` 中的 `Host` 别名。

<p align="center">
  <img src="docs/images/gpupulse-overview.jpg" width="410" alt="三台八卡服务器的监控面板">
  <img src="docs/images/gpupulse-detail.png" width="410" alt="GPU 显存、功耗与计算进程详情">
  <br>
  <sub>界面展示使用模拟服务器数据</sub>
</p>

## 使用

- 点击菜单栏脉冲图标打开面板，悬停可查看空闲数，右键菜单栏图标可快速刷新或打开设置。可在设置中开启「菜单栏显示空闲数」。
- 顶部单行总览直接呈现空闲/总数、三态比例细条与快捷筛选，无冗余嵌套卡片，整体面板宽度仅 356 pt。
- 每台服务器以精密显卡槽位排布：空闲卡以翠绿底灯与卡号直观标识，占显存卡显示已用显存与纵向液位，运行中卡显示利用率与显存液位。悬停任意槽位可在底栏实时读取显存、温度与占用者；点击主机右侧 `空闲/总数` 可一键复制空闲卡 `CUDA_VISIBLE_DEVICES`。
- 点击任意显卡进入紧凑详情页，支持 `←`/`→` 切换同机显卡，查看计算负载、显存、温度、功耗、延迟及计算进程，一键复制 `CUDA_VISIBLE_DEVICES` 或 `ssh` 登录命令。按 Esc 或点击返回键回到列表，⌘R 刷新，⌘Q 退出。
- 进入设置，可从 `~/.ssh/config` 中的具体 Host 条目一键添加服务器，或手动填写别名。建议列表只扫描本地配置，添加后才开始查询。
- 自动刷新可选 15 秒、30 秒、1 分钟或 2 分钟。各台服务器独立采样和退避重试，唤醒 Mac 时会立即刷新。
- 连接失败时，面板保留上次数据及采样时间。悬停摘要和空闲筛选只统计仍然有效的快照。可单独重试某台服务器，自动重试的间隔上限为 2 分钟。

## 状态判定

| 颜色 | 状态 | 含义 |
| --- | --- | --- |
| 翠绿 | 空闲 | 利用率低于 10%、显存占用低于 max(1 GiB, 5%)，且没有计算进程 |
| 琥珀黄 | 已占用 | 利用率低于 10%，但已有计算进程或显存被明显占用 |
| 玫瑰红 | 运行中 | GPU 利用率达到 10% 或以上 |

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

GitHub Releases 中的 1.1.0 是 SwiftUI 版，MyGo 版可使用当前分支的本地构建产物。

当前公开安装包采用临时签名，尚未经过 Apple notarization。若 Gatekeeper 首次阻止启动，请在 Finder 中右键应用并选择“打开”。从源码构建不受此分发限制。

若希望登录后自动启动，可将应用加入“系统设置 → 通用 → 登录项”。

## 从源码构建

本分支采用纯 Go（`CGO_ENABLED=0`）+ MyGo v0.10.0 原生 UI 构建，配置保存在 `~/Library/Application Support/GPUPulse/config.json`。

在当前仓库目录运行：

```bash
go test ./...
CONFIGURATION=release ./script/build_and_run.sh --build
open dist/GPUPulse.app
```

`./script/build_and_run.sh --verify` 会检查签名并单独启动一个空配置实例。`--preview` 可在独立窗口中查看实际监控面板，`--onboarding-preview` 使用内存中的设置体验首次配置流程。

## 隐私与安全

- 默认服务器列表为空；
- 服务器别名与刷新间隔只保存在当前 Mac 的 `UserDefaults`；
- 配置不会写入 `.app`，也不会随安装包或源码分发；
- SSH 认证完全交给 macOS 的 OpenSSH 和用户已有的配置；
- 输入的主机名经过白名单校验，不能注入 SSH 参数或 Shell 片段；
- 远端只执行只读查询：`nvidia-smi` 与 `ps`。

## 项目结构

- `main.go`、`views.go`、`settings.go` 创建菜单栏、监控面板和设置窗口。
- `monitor.go` 调度刷新，管理每台服务器的快照、有效期和重试。
- `ssh.go`、`remote.sh`、`gpu.go` 执行远程只读查询、解析结果并判定设备状态。
- `config.go` 使用纯 Go 原子写入本地 JSON 配置，首次运行自动迁移旧版主机列表。`aliases.go` 从 SSH 配置提取候选别名。

欢迎通过 Issue 报告问题或提出建议。提交代码前请阅读 [CONTRIBUTING.md](CONTRIBUTING.md)。

## License

[MIT](LICENSE) © 2026 Feiyang Duan
