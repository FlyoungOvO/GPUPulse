# GPUPulse（GPU 雷达）

[![macOS 14+](https://img.shields.io/badge/macOS-14%2B-111111?logo=apple)](https://www.apple.com/macos/)
[![MyGo v0.10.0](https://img.shields.io/badge/MyGo-v0.10.0-007C60)](https://github.com/egoist/mygo/tree/v0.10.0)
[![License: MIT](https://img.shields.io/badge/License-MIT-3DA639.svg)](LICENSE)

GPUPulse 是一个基于纯 Go 与 [MyGo](https://github.com/egoist/mygo) 构建的原生 macOS 菜单栏工具。点击菜单栏脉冲图标，即可同时查看多台 SSH 服务器上每张 NVIDIA GPU 的实时状态，不再需要逐台登录执行 `nvidia-smi`。

它不会预置任何服务器，也不会把开发者的服务器信息放进应用。首次启动后，只需添加你自己 `~/.ssh/config` 中的 `Host` 别名。

<p align="center">
  <img src="docs/images/gpupulse-overview.jpg" width="356" alt="三台八卡服务器的现代极简监控面板">
  &nbsp;&nbsp;
  <img src="docs/images/gpupulse-detail.png" width="356" alt="GPU 双环仪表与计算进程详情">
  <br>
  <sub>界面展示使用模拟服务器数据，自动适配 macOS 浅色 / 深色模式与原生毛玻璃材质</sub>
</p>

## 特性与使用

- **现代极简紧凑面板（356 pt）**：采用柔光环境渐层、大圆角磨砂悬浮卡片与 Apple `SF Pro Rounded` 圆角数字排版，顶部以迷你空闲率光环直观汇总集群余量；支持右键菜单栏图标快捷操作及可选「菜单栏显示空闲数」。
- **迷你状态环（Mini-Ring）可视化**：每张 GPU 以圆润的 Oklab 渐变光球/状态环呈现——**空闲卡**为通透翠绿光球，**占显存卡**为靛蓝显存占比环并标示已用显存，**运行中卡**为珊瑚橙算力占比环并标示实时利用率；「只看空闲」模式下保持物理槽位对齐。
- **零延迟底栏实时遥测**：鼠标划过任意状态环，底栏即刻展示显存、温度与占用者；点击主机右上角 `N 空闲` 胶囊可一键复制该机所有空闲卡的 `CUDA_VISIBLE_DEVICES`。
- **双环详情页**：点击任意显卡进入详情，以双环仪表直观呈现计算负载与显存占用，搭配温度/功耗/延迟摘要与进程列表，支持 `←`/`→` 切换同机显卡，一键复制 `CUDA_VISIBLE_DEVICES` 或 `ssh` 命令；按 `Esc` 返回，`⌘R` 刷新，`⌘Q` 退出。
- **自动发现与弹性采样**：设置页自动读取 `~/.ssh/config` 中的具体 `Host` 条目支持一键添加；自动刷新可选 15 秒 / 30 秒 / 1 分钟 / 2 分钟，各节点独立采样、异常指数退避（上限 2 分钟），唤醒 Mac 时立即刷新。

## 状态环语义

| 形态 | 状态 | 含义 |
| --- | --- | --- |
| 翠绿光球 | 空闲 | 利用率低于 10%、无计算进程，且显存占用低于 max(1 GiB, 5%) |
| 靛蓝显存环 | 已占用 | 利用率低于 10%，但已有计算进程或显存被明显占用（弧长代表显存占比） |
| 珊瑚算力环 | 运行中 | GPU 利用率达到 10% 或以上（弧长代表实时算力利用率） |

## 使用要求

- macOS 14 或更高版本；
- 远端服务器已安装 NVIDIA 驱动，且可执行 `nvidia-smi`；
- 已在 `~/.ssh/config` 中配置服务器与 SSH 公钥免密登录，并已在 Terminal 中确认过主机指纹。

GPUPulse 以 `BatchMode=yes` 非交互模式调用系统 `/usr/bin/ssh -T ... /bin/sh -s`，兼容 `bash`/`zsh`/`fish`/`tcsh` 等远端登录 Shell，不会弹出密码框或绕过主机校验，单台连接超时为 9 秒。

## 安装与构建

### 从源码构建（推荐，最新 MyGo 纯 Go 版）

需要 **macOS 14+** 与 **Go 1.27+**（采用 `CGO_ENABLED=0` 纯 Go 编译）：

```bash
go test ./...
CONFIGURATION=release ./script/build_and_run.sh --build
open dist/GPUPulse.app
```

- 将 `dist/GPUPulse.app` 拖入 `/Applications` 即可长期使用；若希望开机自启，可加入「系统设置 → 通用 → 登录项」。
- `./script/build_and_run.sh --verify` 可校验签名并启动空配置冒烟实例；`--preview` 与 `--onboarding-preview` 可在独立窗口预览面板与首次引导。

### 预构建安装包

[Releases](https://github.com/FlyoungOvO/GPUPulse/releases) 中目前提供的 1.1.0 为早期 SwiftUI 归档版本，最新纯 Go + MyGo 版本请直接从源码构建。若首次打开预构建包被 Gatekeeper 拦截，请在 Finder 中右键选择「打开」。

## 隐私与安全

- 默认服务器列表为空，配置不会写入 `.app`，也不会随源码或安装包分发；
- 服务器别名、刷新间隔与菜单栏选项仅保存在本机 `~/Library/Application Support/GPUPulse/config.json`（权限 `0600`）；
- SSH 认证完全交由 macOS OpenSSH 与用户本地配置处理，主机名经严格白名单校验，防止参数或 Shell 注入；
- 远端仅执行只读查询（`nvidia-smi` 与 `ps`），并对输出缓冲区设置安全上限。

## 项目结构

- `main.go`、`design.go`、`views.go`、`detail.go`、`settings.go`：菜单栏、视觉系统、主面板、GPU 详情与设置窗口。
- `monitor.go`：并发调度刷新、快照新鲜度统计、退避重试与剪贴板反馈。
- `ssh.go`、`remote.sh`、`gpu.go`：远端只读采集、输出清洗解析与三态判定。
- `config.go`、`aliases.go`：纯 Go 原子化本地 JSON 配置存储与 `~/.ssh/config` 别名发现。

欢迎通过 Issue 报告问题或提出建议。提交代码前请阅读 [CONTRIBUTING.md](CONTRIBUTING.md)。

## License

[MIT](LICENSE) © 2026 Feiyang Duan
