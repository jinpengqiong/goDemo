package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	// 设置路由处理器
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api/hello", helloHandler)
	http.HandleFunc("/api/time", timeHandler)
	http.HandleFunc("/api/user", userHandler)

	// 启动服务器
	port := ":8080"
	fmt.Printf("Web服务器启动在 http://localhost%s\n", port)
	fmt.Println("访问路径:")
	fmt.Println("  主页: http://localhost:8080/")
	fmt.Println("  Hello API: http://localhost:8080/api/hello")
	fmt.Println("  Time API: http://localhost:8080/api/time")
	fmt.Println("  User API: http://localhost:8080/api/user?name=张三")
	fmt.Println("\n按 Ctrl+C 停止服务器")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}

// 主页处理器
func homeHandler(w http.ResponseWriter, r *http.Request) {
	html := `
	<!DOCTYPE html>
	<html lang="zh-CN">
	<head>
		<meta charset="UTF-8">
		<meta name="viewport" content="width=device-width, initial-scale=1.0">
		<title>Go Web服务器</title>
		<style>
			body {
				font-family: Arial, sans-serif;
				max-width: 800px;
				margin: 50px auto;
				padding: 20px;
				background-color: #f5f5f5;
			}
			h1 {
				color: #00ADD8;
			}
			.api-list {
				background: white;
				padding: 20px;
				border-radius: 8px;
				box-shadow: 0 2px 4px rgba(0,0,0,0.1);
			}
			.api-item {
				margin: 10px 0;
				padding: 10px;
				background: #f9f9f9;
				border-left: 4px solid #00ADD8;
			}
			a {
				color: #00ADD8;
				text-decoration: none;
			}
			a:hover {
				text-decoration: underline;
			}
		</style>
	</head>
	<body>
		<h1>🚀 欢迎使用Go Web服务器</h1>
		<div class="api-list">
			<h2>可用的API端点:</h2>
			<div class="api-item">
				<strong>GET /api/hello</strong><br>
				<a href="/api/hello">测试链接</a> - 返回欢迎消息
			</div>
			<div class="api-item">
				<strong>GET /api/time</strong><br>
				<a href="/api/time">测试链接</a> - 返回当前服务器时间
			</div>
			<div class="api-item">
				<strong>GET /api/user?name=你的名字</strong><br>
				<a href="/api/user?name=张三">测试链接</a> - 返回用户问候
			</div>
		</div>
	</body>
	</html>
	`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

// Hello API处理器
func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	response := `{"message": "Hello from Go Web Server!", "status": "success"}`
	fmt.Fprint(w, response)
}

// Time API处理器
func timeHandler(w http.ResponseWriter, r *http.Request) {
	currentTime := time.Now().Format("2006-01-02 15:04:05")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	response := fmt.Sprintf(`{"time": "%s", "timestamp": %d}`, currentTime, time.Now().Unix())
	fmt.Fprint(w, response)
}

// User API处理器
func userHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "访客"
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	response := fmt.Sprintf(`{"message": "你好, %s!", "user": "%s"}`, name, name)
	fmt.Fprint(w, response)
}
