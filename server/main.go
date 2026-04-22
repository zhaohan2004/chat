package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

var (
	clients   = make(map[net.Conn]string)
	wg        sync.Mutex
	broadcast = make(chan string)
)

func main() {
	//1.监听端口 IP地址  你的电脑会有很多程序，需要一个端口来标识一个程序
	//127.0.0.1  本地环回地址  本机IP
	fmt.Println("服务器开始监听...")
	listen, err := net.Listen("tcp", "0.0.0.0:20000")
	if err != nil {
		fmt.Println("监听失败：", err)
	}
	defer func(listen net.Listener) {
		err := listen.Close()
		if err != nil {
			return
		}
	}(listen)
	fmt.Println("聊天室已开启，开始监听端口20000")

	//启动广播，向已连接上的客户端和服务端发信息
	go Broadcast(broadcast)
	defer close(broadcast)

	for {
		//接受请求 阻塞等待 建立连接
		conn, err := listen.Accept()
		if err != nil {
			fmt.Println("listen.Accept连接出错：", err)
			continue
		}
		go process(conn)
	}
}

// Broadcast 广播
func Broadcast(broadcast <-chan string) {
	for massage := range broadcast {
		wg.Lock()
		for conn := range clients {
			_, err := conn.Write([]byte(massage))
			if err != nil {
				fmt.Printf("conn.Write发送给 %s 信息失败：%v", clients[conn], err)
			}
		}
		wg.Unlock()
	}
}

// process 处理单个连接处理
func process(conn net.Conn) {
	defer func(conn net.Conn) {
		err := conn.Close()
		if err != nil {
			fmt.Println("连接关闭失败：", err)
		}
	}(conn)

	//断开连接时处理
	defer func() {
		broadcast <- "<" + clients[conn] + ">" + "退出聊天群"
		delete(clients, conn)
	}()

	//用户名接收
	var name = make([]byte, 10)
	n, err := conn.Read(name)
	if err != nil {
		fmt.Println("用户名接收失败：", err)
		return
	}

	//检查重名后将用户名和它对应的连接加入clients中
	wg.Lock()
	for _, existingName := range clients {
		if existingName == string(name[:n]) {
			wg.Unlock()
			_, err = conn.Write([]byte("用户名已被占用,请重新运行后再输入名字\n"))
			return
		}
	}
	clients[conn] = string(name[:n])
	wg.Unlock()

	fmt.Printf("系统：%v加入聊天室\n", clients[conn])

	//读取用户发送的信息
	for {
		//超时时间30分钟
		conn.SetDeadline(time.Now().Add(30 * time.Minute))

		reader := bufio.NewReader(conn)
		buf := make([]byte, 1024)
		n, err := reader.Read(buf)
		if err != nil {
			fmt.Printf("系统：%v退出聊天室\n", clients[conn])
			break
		}
		text := strings.TrimSpace(string(buf[:n]))
		//查看在线用户
		if text == "list" {
			getUserlist(conn)
			continue
		}
		//与指定用户进行聊天
		if strings.HasPrefix(text, "@") {
			parts := strings.SplitN(text[1:], " ", 2)
			if len(parts) == 2 && parts[1] != "" {
				sendPrivate(conn, string(name[:n]), parts[0], parts[1])
			} else {
				conn.Write([]byte("[系统] 私聊格式: @用户名 消息内容\n"))
			}
			continue
		}
		fmt.Printf(">%v :%s", clients[conn], string(buf[:n]))
		broadcast <- clients[conn] + ":" + string(buf[:n])
	}
}

// sendPrivate 私聊：与目标用户进行聊天
func sendPrivate(senderConn net.Conn, senderName, targetName, msg string) {
	wg.Lock()
	var targetConn net.Conn
	for conn, name := range clients {
		if name == targetName {
			targetConn = conn
			break
		}
	}
	wg.Unlock()
	if targetConn == nil {
		senderConn.Write([]byte("[系统] 用户 \"" + targetName + "\" 不在线或不存在\n"))
		return
	}
	if targetConn == senderConn {
		senderConn.Write([]byte("[系统] 不能给自己发私聊\n"))
		return
	}
	_, _ = targetConn.Write([]byte("[私聊] <" + senderName + "> 悄悄对你说: " + msg))
	senderConn.Write([]byte("[私聊] 你对 <" + targetName + "> 说: " + msg))
}

// getUserlist 获取用户列表
func getUserlist(conn net.Conn) {
	wg.Lock()
	var userList []string
	for _, name := range clients {
		userList = append(userList, name)
	}
	wg.Unlock()
	_, err := conn.Write([]byte("【在线用户】：" + strings.Join(userList, ",")))
	if err != nil {
		fmt.Println("用户列表传入错误")
	}
}
