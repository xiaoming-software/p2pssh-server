package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/xiaoming-software/p2pssh-server/internal/callback"
	"github.com/xiaoming-software/p2pssh-server/internal/webrpc"
)

func usage() {
	fmt.Fprintf(os.Stderr, `p2pssh-server — P2P remote shell / SSH forward (webrpc)

Connect with File2File Desktop → P2P SSH. In-app shell uses a local PTY;
external ssh -p forwards to the local SSH port.

Usage:
  p2pssh-server --token TOKEN --passwd PASSWD --permission PERMISSION [options]

Flags:
  --token         webrpc token (required)
  --passwd        webrpc token password (required)
  --permission    webrpc permission required by the peer OpenSession (required)
  --ssh-host      local SSH host for tcp mode (default 127.0.0.1)
  --ssh-port      local SSH port for tcp mode (default 22)

中文:
  基于 webrpc 的 P2P 远程终端 / SSH 转发服务端。
  客户端使用 File2File 桌面端「P2P SSH」。
  应用内终端走 shell PTY；外部 ssh -p 走本机端口转发。
`)
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("p2pssh-server ")

	token := flag.String("token", "", "webrpc token")
	passwd := flag.String("passwd", "", "webrpc password")
	permission := flag.String("permission", "", "webrpc permission")
	sshHost := flag.String("ssh-host", "127.0.0.1", "local SSH host")
	sshPort := flag.Int("ssh-port", 22, "local SSH port")
	flag.Usage = usage
	flag.Parse()

	if *token == "" || *passwd == "" || *permission == "" {
		usage()
		os.Exit(2)
	}
	if *sshPort <= 0 || *sshPort > 65535 {
		log.Fatalf("非法 ssh-port: %d", *sshPort)
	}
	if *sshHost == "" {
		*sshHost = "127.0.0.1"
	}

	client, err := webrpc.Open(*token, *passwd, *permission)
	if err != nil {
		log.Fatalf("webrpc: %v", err)
	}
	defer client.Close()

	log.Printf("webrpc 客户端已创建，等待登录...")
	if err := client.WaitLogin(2*time.Second, 30*time.Second); err != nil {
		log.Fatal(err)
	}
	log.Printf("webrpc 登录成功 status=%d", client.LoginStatus())

	tcpPort := client.ReceivePort()
	if tcpPort <= 0 {
		log.Fatalf("无效的回调端口: %d", tcpPort)
	}

	mgr := callback.NewManager(*sshHost, *sshPort, func(sessionID uint32, data []byte) int {
		return client.SendData(sessionID, data, 5000)
	})
	defer mgr.CloseAll()

	go callback.Listen(tcpPort, mgr)

	log.Printf("转发目标(tcp模式): %s:%d", *sshHost, *sshPort)
	log.Printf("回调端口: %d", tcpPort)
	log.Printf("服务已就绪：应用内终端走 shell PTY；外部 ssh -p 走本机端口转发")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-sig:
			log.Println("正在退出")
			return
		case <-ticker.C:
			log.Printf("当前会话数: %d", client.SessionSize())
		}
	}
}
