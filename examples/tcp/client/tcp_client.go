package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	// 连接到服务器端的8888端口
	conn, err := net.Dial("tcp", "localhost:8888")
	if err != nil {
		log.Fatalf("无法连接到服务器: %v", err)
	}
	defer conn.Close()

	fmt.Println("已连接到服务器 localhost:8888")
	fmt.Println("输入数据（每行发送一次），输入 'exit' 退出程序")

	// 创建标准输入读取器
	scanner := bufio.NewScanner(os.Stdin)

	for {
		// 提示用户输入
		fmt.Print("> ")

		// 读取一行输入
		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())

		// 检查是否输入了 exit
		if line == "exit" {
			fmt.Println("退出程序...")
			break
		}

		// 如果输入为空，跳过
		if line == "" {
			continue
		}

		// 发送数据到服务器（添加换行符）
		_, err := fmt.Fprintf(conn, "%s\n", line)
		if err != nil {
			log.Printf("发送数据失败: %v", err)
			break
		}

		fmt.Printf("已发送: %s\n", line)
	}

	if err := scanner.Err(); err != nil {
		log.Printf("读取输入时出错: %v", err)
	}
}
