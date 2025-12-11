package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

func main() {
	// 监听8888端口
	listener, err := net.Listen("tcp", ":8888")
	if err != nil {
		log.Fatalf("无法启动服务器: %v", err)
	}
	defer listener.Close()

	fmt.Println("TCP服务器已启动，监听端口: 8888")
	fmt.Println("等待客户端连接...")

	for {
		// 接受客户端连接
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("接受连接失败: %v", err)
			continue
		}

		// 处理每个客户端连接（使用goroutine支持多客户端）
		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()

	clientAddr := conn.RemoteAddr().String()
	fmt.Printf("客户端已连接: %s\n", clientAddr)

	// 创建读取器来读取客户端发送的数据
	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		line := scanner.Text()
		fmt.Printf("[%s] 收到数据: %s\n", clientAddr, line)

		// 可以在这里添加服务器端的响应逻辑
		// 例如：回显数据给客户端
		// fmt.Fprintf(conn, "服务器收到: %s\n", line)
	}

	if err := scanner.Err(); err != nil {
		log.Printf("读取客户端数据时出错 [%s]: %v", clientAddr, err)
	}

	fmt.Printf("客户端已断开: %s\n", clientAddr)
}

