# Go语言学习项目

这是一个用于学习Go语言的示例项目，包含了Go语言的各种基础知识和常用功能。

## 项目结构

```
goDemo/
├── main.go                 # 主程序入口
├── basics/                 # 基础语法示例
│   ├── variables.go       # 变量和常量
│   ├── datatypes.go       # 数据类型
│   ├── functions.go       # 函数
│   └── controlflow.go     # 流程控制
├── advanced/              # 进阶内容
│   ├── structs.go        # 结构体
│   ├── interfaces.go     # 接口
│   ├── goroutines.go     # 并发编程
│   └── channels.go       # 通道
├── examples/              # 实用示例
│   ├── webserver.go      # Web服务器
│   └── fileops.go        # 文件操作
└── README.md             # 项目说明
```

## 如何运行

### 运行主程序
```bash
go run main.go
```

### 运行特定示例
```bash
# 运行Web服务器示例
go run examples/webserver.go

# 运行文件操作示例
go run examples/fileops.go
```

### 编译项目
```bash
go build -o goDemo main.go
./goDemo
```

## 学习路径

1. **基础语法** (`basics/`)
   - 变量和常量的声明
   - 基本数据类型
   - 函数的定义和使用
   - 流程控制（if, for, switch）

2. **进阶内容** (`advanced/`)
   - 结构体和方法
   - 接口的使用
   - Goroutines并发编程
   - Channel通道通信

3. **实用示例** (`examples/`)
   - 创建简单的Web服务器
   - 文件读写操作

## 学习资源

- [Go官方文档](https://golang.org/doc/)
- [Go语言之旅](https://tour.golang.org/welcome/1)
- [Go by Example](https://gobyexample.com/)

