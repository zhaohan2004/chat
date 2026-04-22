package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	//1.建立连接
	conn, err := net.Dial("tcp", "localhost:20000")
	if err != nil {
		fmt.Println("与服务器连接失败")
		return
	}
	defer func(conn net.Conn) {
		err := conn.Close()
		if err != nil {
			fmt.Println("连接关闭失败", err)
		}
	}(conn)

	//获取用户输入
	reader := bufio.NewReader(os.Stdin)
	//用户输入名字
	for {
		fmt.Println("请输入你在聊天时的名字：")
		name, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("名字读取错误")
			return
		}
		name = strings.TrimSpace(name)
		if name == "" {
			fmt.Println("名字不能为空")
			continue
		}
		if strings.Contains(name, " ") {
			fmt.Println("名字中间不能有空格")
			continue
		}

		if len(name) > 10 {
			fmt.Println("名字不能超过10位")
			continue
		}

		//将名字传入服务端
		buf := make([]byte, 10)
		n, err := conn.Write([]byte(name))
		if err != nil {
			fmt.Println("发送用户名失败：", err)
			return
		}
		
		userName := strings.TrimSpace(string(buf[:n]))
		if strings.Contains(userName, "已被占用") {
			fmt.Println(userName)
			return
		}
		break
	}
	go receiveMessage(conn)
	sendMessage(conn)
}

// receiveMessage 接收服务端信息打印
func receiveMessage(conn net.Conn) {
	buf := make([]byte, 1024)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			fmt.Println("与服务端的连接断开")
			return
		}
		fmt.Printf("%s", string(buf[:n]))
	}
}

// 发送客户端消息给服务端
func sendMessage(conn net.Conn) {
	input := bufio.NewReader(os.Stdin)
	fmt.Println("请输入你要发的信息(输入quit退出)：")
	for {
		readerString, err := input.ReadString('\n')
		if err != nil {
			fmt.Println("读取终端输入错误：", err)
			return
		}
		inputInfo := strings.TrimSpace(readerString)
		if strings.EqualFold(inputInfo, "quit") {
			fmt.Println("退出聊天室...")
			return
		}

		if strings.EqualFold(inputInfo, "") {
			fmt.Println("你输入的信息为空")
			continue
		}

		_, err = conn.Write([]byte(readerString))
		if err != nil {
			fmt.Printf("输出出现异常：%v", err)
			return
		}
	}
}
