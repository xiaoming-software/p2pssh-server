# p2pssh-server

基于 webrpc 的 **P2P 远程终端 / SSH 端口转发** 服务端。装在没有公网 IP 的电脑、树莓派或家用主机上，用 [File2File](https://github.com/xiaoming-software/File2File-Desktop) 桌面端的「P2P SSH」连回去。

- 用户侧不必自建中转服务器（frp 常见做法）
- 不必先组一套虚拟局域网（Tailscale 常见做法）
- 设备用 webrpc Token 标识，不必记住内网 IP
- 需要：webrpc Token / 密码 / 口令，以及 File2File 作为客户端

webrpc 负责信令与穿透；对端优先走点对点加密通道。本程序不做独立的账号登录界面。

简体中文 · [English](README.en.md)

![File2File 桌面端通过 P2P SSH 连接本服务端的使用截图](img/p2pssh.png)

## 它解决什么问题

家里的 Mac、Linux 小主机、树莓派、公司内网机器，常常没有公网 IP。远程 SSH 时，常见做法是再租一台有公网的机器做中转，或在路由器上做端口映射。人一换网络，地址就变。

p2pssh-server 把这件事收成两个程序：

1. 被访问的设备只跑 `p2pssh-server`
2. 人这一侧打开 File2File → P2P SSH，选这台设备

连上之后有两种用法：

| 模式 | 触发 | 作用 |
|------|------|------|
| **shell（推荐）** | 应用内「新建终端」 | 服务端直接开登录 shell 的 PTY，字节经 webrpc 传到 xterm。**不依赖本机 sshd，不依赖客户端系统 ssh** |
| **tcp** | 本机 `ssh -p <本地端口>` | 把 TCP 转到本机 `--ssh-host/--ssh-port`（默认 `127.0.0.1:22`），给外部 SSH 客户端用 |

鉴权走 webrpc token / 口令；shell 以服务进程用户身份运行。

## 和 frp / ngrok / Tailscale SSH 的差异

| 方案 | 用户通常要额外准备什么 | p2pssh-server 的差异 |
|------|------------------------|----------------------|
| **frp** | 一台有公网的机器，自己部署 `frps`，再配端口 | 用户不必自建中转服务器；被访问端跑本服务，人这边用 File2File |
| **ngrok** | SaaS 账号，常得到一个公网地址 / 隧道 URL | 设备用 Token 标识，客户端是 File2File，不走「先暴露一个公网入口」的模型 |
| **Tailscale SSH** | 两端安装 Tailscale，加入同一虚拟网，再走 MagicDNS / ACL | 被访问端只跑 `p2pssh-server`，不必先组 overlay 虚拟网 |
| **p2pssh-server** | webrpc Token + File2File Desktop | 无公网 IP 可连；应用内终端可不依赖 `sshd`；tcp 模式仍可把流量转到本机 SSH |

适用范围：本工具用于远程进入自己的机器。它不是通用 HTTP 内网穿透，也不替代所有 VPN 场景。长期运行请用专用账号，口令不要留空。

## 常见问题

**没有公网 IP 能 SSH 吗？**  
能。被访问设备跑 `p2pssh-server`，另一台电脑用 File2File 的 P2P SSH 连接。

**一定要自己租一台 VPS 做中转吗？**  
不必。用户侧不用像 frp 那样自己养一台 `frps`。连通依赖 webrpc 的 Token 与 P2P 通道。

**一定要先装 Tailscale、进同一个虚拟网吗？**  
不必。两端不必先组成 overlay 网络；File2File 按 Token 找到已登记的设备。

**应用内终端一定要开 sshd 吗？**  
不必。Linux / macOS 上的 shell 模式由服务端直接开 PTY。只有 tcp 模式（系统 `ssh -p`）才需要本机 `sshd`。

**Windows 能用吗？**  
Windows 服务端目前提供 tcp 转发，给外部 SSH 客户端用。应用内 shell 请把服务端放在 Linux 或 macOS 上。

**客户端用什么？**  
File2File Desktop 的「P2P SSH」。Token 可在 [webrpc.cn](https://www.webrpc.cn/) 申请，或用 File2File 一键注册领取体验 Token。

## 依赖

- Go 1.22+（darwin/linux 的 shell PTY 为纯 Go，可在 macOS 上交叉编译）
- webrpc token / 密码 / 口令
- **tcp 模式**才需要本机 `sshd`；仅用应用内终端时不必开 SSH

## 编译

```bash
chmod +x build.sh
./build.sh
```

全程 `CGO_ENABLED=0`。产物在 `dist/`：

| 平台 | 路径 |
|------|------|
| macOS arm64 | `dist/darwin-arm64/p2pssh-server`（shell PTY） |
| Linux amd64 | `dist/linux-amd64/p2pssh-server`（shell PTY） |
| Linux arm64 | `dist/linux-arm64/p2pssh-server`（shell PTY） |
| Windows amd64 | `dist/windows-amd64/p2pssh-server.exe`（仅 tcp 转发；shell 请用 Linux/macOS） |

webrpc 动态库已从 `sdk/` 嵌入。

## 发布到 GitHub Release

先 `./build.sh`，再：

```bash
# 在 scripts/publish-release.sh 顶部改 VERSION，或临时覆盖
VERSION=0.1.0 ./scripts/publish-release.sh
# 只打包不上传：
# ./scripts/publish-release.sh --dry-run
```

需已安装并登录 `gh`（`brew install gh && gh auth login`）。

## 运行

```bash
./p2pssh-server \
  --token YOUR_TOKEN \
  --passwd YOUR_PASSWD \
  --permission YOUR_PERMISSION
```

| 参数 | 默认 | 说明 |
|------|------|------|
| `--ssh-host` | `127.0.0.1` | tcp 模式转发地址 |
| `--ssh-port` | `22` | tcp 模式转发端口 |

然后在另一台电脑打开 File2File，登录后进入 P2P SSH → 新建隧道，选这台设备。

- 只想在窗口里敲命令：点「新建终端」（Linux / macOS 服务端）
- 想用系统自带的 ssh：看界面给出的端口，执行 `ssh -p 端口 用户名@127.0.0.1`

## 协议概要（已冻结，改行为须换 magic）

- webrpc 数据帧 magic 第 4 字节为 `4`
- 一个 webrpc 会话对应客户端一个本地监听端口（tcp 模式）
- `OpOpen` payload：`shell` → PTY；空/`tcp` → 拨号本机 SSH
- `OpResize`：cols/rows 各 u16 LE（仅 shell）
- 会话内 `channel` + `seq` 复用多路

**通道时序（客户端 / 本服务必须同时遵守）：**

1. 客户端先登记 `channel` 接收状态，再发 `OpOpen`
2. 服务端资源就绪后发 `OpOpenAck`，**之后**才允许对该 channel 发 `OpData`
3. 任一方 `OpClose` 后忽略该 channel 后续帧

详情见 `internal/tunnel/protocol.go`。升级时请客户端与本服务端一起发布，避免只升一边。

## 相关项目

| 项目 | 说明 |
|------|------|
| [File2File Desktop](https://github.com/xiaoming-software/File2File-Desktop) | P2P SSH 客户端，同时提供聊天与个人网盘 |
| [webrpc](https://www.webrpc.cn/) | P2P 通道与 Token |
| [mywebdisk](https://github.com/xiaoming-software/mywebdisk) | 个人网盘服务端 |

## License

与项目仓库保持一致。
