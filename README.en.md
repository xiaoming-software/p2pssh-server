# p2pssh-server

A webrpc-based **P2P remote shell / SSH port-forward** server. Install it on a computer, Raspberry Pi, or home machine that has no public IP, then connect back from the P2P SSH feature in [File2File](https://github.com/xiaoming-software/File2File-Desktop) Desktop.

- You do not need to run your own relay VPS (the usual frp setup)
- You do not need to join a virtual overlay network first (the usual Tailscale setup)
- The device is identified by a webrpc token; you do not need to remember a LAN IP
- You need: a webrpc token / password / permission, and File2File as the client

webrpc provides signaling and NAT traversal. Peers prefer an encrypted peer-to-peer path. This program does not include a separate login UI.

[简体中文](README.md) · English

![Screenshot: File2File Desktop connected via P2P SSH to this server](img/p2pssh.png)

## What problem it solves

Home Macs, Linux mini PCs, Raspberry Pis, and office LAN machines often have no public IP. Remote SSH usually means renting a public relay or setting up router port forwarding. Addresses change when you switch networks.

p2pssh-server reduces that to two programs:

1. The target device runs only `p2pssh-server`
2. You open File2File → P2P SSH and select that device

After connecting, there are two modes:

| Mode | Trigger | Behavior |
|------|---------|----------|
| **shell (recommended)** | In-app “New terminal” | The server opens a login-shell PTY and streams bytes over webrpc to xterm. **No local `sshd` required, no system `ssh` required on the client** |
| **tcp** | Local `ssh -p <port>` | Forwards TCP to local `--ssh-host/--ssh-port` (default `127.0.0.1:22`) for an external SSH client |

Auth uses the webrpc token / permission. The in-app shell runs as the server process user.

## How it differs from frp / ngrok / Tailscale SSH

| Option | What you usually prepare | How p2pssh-server differs |
|--------|--------------------------|---------------------------|
| **frp** | A public machine, self-hosted `frps`, mapped ports | You do not host your own relay; the target runs this server, and you connect with File2File |
| **ngrok** | A SaaS account and often a public URL / tunnel | Devices are identified by token; the client is File2File, not a public HTTP/TCP ingress URL |
| **Tailscale SSH** | Tailscale on both ends, same virtual network, MagicDNS / ACLs | The target only runs `p2pssh-server`; you do not have to form an overlay network first |
| **p2pssh-server** | webrpc token + File2File Desktop | Works without a public IP; in-app shell can skip `sshd`; tcp mode can still forward to local SSH |

Scope: this tool is for remoting into your own machines. It is not a general HTTP tunnel, and it does not replace every VPN use case. For long-running hosts, start it under a dedicated account and do not leave the permission empty.

## FAQ

**Can I SSH into a machine with no public IP?**  
Yes. Run `p2pssh-server` on the target, then connect from File2File P2P SSH on another computer.

**Do I have to rent a VPS as a relay?**  
No. You do not self-host an `frps`-style relay. Connectivity uses a webrpc token and the P2P channel.

**Do I have to install Tailscale and join the same virtual network?**  
No. The two sides do not need an overlay network first. File2File finds the registered device by token.

**Does the in-app terminal require `sshd`?**  
No. On Linux / macOS, shell mode opens a PTY directly. Only tcp mode (`ssh -p`) needs local `sshd`.

**Does Windows work?**  
The Windows server currently provides tcp forwarding for an external SSH client. For the in-app shell, run the server on Linux or macOS.

**What is the client?**  
File2File Desktop P2P SSH. Get a token at [webrpc.cn](https://www.webrpc.cn/), or use File2File one-click signup for a trial token.

## Requirements

- Go 1.22+ (shell PTY on darwin/linux is pure Go; cross-build from macOS is fine)
- webrpc token / password / permission
- Local `sshd` only for **tcp** mode; in-app shell does not need sshd

## Build

```bash
chmod +x build.sh
./build.sh
```

Always `CGO_ENABLED=0`. Binaries land in `dist/`:

| Platform | Path |
|----------|------|
| macOS arm64 | `dist/darwin-arm64/p2pssh-server` (shell PTY) |
| Linux amd64 | `dist/linux-amd64/p2pssh-server` (shell PTY) |
| Linux arm64 | `dist/linux-arm64/p2pssh-server` (shell PTY) |
| Windows amd64 | `dist/windows-amd64/p2pssh-server.exe` (tcp forward only; use Linux/macOS for shell) |

The webrpc runtime library is embedded from `sdk/`; no extra shared libraries to ship.

## Publish to GitHub Release

Run `./build.sh` first, then:

```bash
# Edit VERSION at the top of scripts/publish-release.sh, or override:
VERSION=0.1.0 ./scripts/publish-release.sh
# Package only (no upload):
# ./scripts/publish-release.sh --dry-run
```

Requires `gh` installed and logged in (`brew install gh && gh auth login`).

## Run

```bash
./p2pssh-server \
  --token YOUR_TOKEN \
  --passwd YOUR_PASSWD \
  --permission YOUR_PERMISSION
```

| Flag | Default | Meaning |
|------|---------|---------|
| `--ssh-host` | `127.0.0.1` | Local SSH host for tcp mode |
| `--ssh-port` | `22` | Local SSH port for tcp mode |

Then open File2File on another computer, sign in, go to P2P SSH → new tunnel, and select this device.

- To type commands in the app: click New terminal (Linux / macOS server)
- To use system `ssh`: copy the port shown in the UI and run `ssh -p PORT user@127.0.0.1`

## Protocol (frozen; changing behavior requires a new magic)

- webrpc data magic byte `4` = P2P SSH
- One webrpc session corresponds to one client local listen port (tcp mode)
- `OpOpen` payload: `shell` → PTY; empty/`tcp` → dial local SSH
- `OpResize`: cols/rows as u16 LE (shell only)
- Multiplex concurrent connections via `channel` ids and per-channel `seq`

**Channel ordering (client and this server must both obey):**

1. Client registers receive state for `channel`, then sends `OpOpen`
2. Server sends `OpOpenAck` only when ready, and **must not** send `OpData` before that Ack
3. Either side may `OpClose`; further frames for that id are ignored

See `internal/tunnel/protocol.go`. Ship desktop client and this server together when upgrading.

## Related projects

| Project | Role |
|---------|------|
| [File2File Desktop](https://github.com/xiaoming-software/File2File-Desktop) | P2P SSH client, plus chat and personal NAS |
| [webrpc](https://www.webrpc.cn/) | P2P transport and tokens |
| [mywebdisk](https://github.com/xiaoming-software/mywebdisk) | Personal NAS server |

## License

Same as the repository.
