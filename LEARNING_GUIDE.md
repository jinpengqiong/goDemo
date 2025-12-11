# Go语言学习指南

## 📚 快速开始

### 运行所有示例
```bash
go run main.go
```

这将运行所有基础和进阶示例，让你快速了解Go语言的各种特性。

## 🎯 学习路线

### 第一阶段：基础语法 (1-2天)

#### 1. 变量和常量 (`basics/variables.go`)
**核心概念：**
- `var` 关键字声明
- 短声明 `:=`
- 常量 `const`
- 批量声明

**动手练习：**
```bash
# 修改 basics/variables.go 添加你自己的变量
go run basics/variables.go
```

#### 2. 数据类型 (`basics/datatypes.go`)
**核心概念：**
- 基本类型：bool, int, float, string
- 复合类型：数组、切片、map
- 指针

**关键要点：**
- 切片是动态数组，可以使用 `append()` 添加元素
- Map 是键值对集合
- 指针使用 `&` 取地址，`*` 取值

#### 3. 函数 (`basics/functions.go`)
**核心概念：**
- 函数定义和调用
- 多返回值
- 可变参数 `...`
- 匿名函数和闭包

**实战技巧：**
```go
// 错误处理的惯用模式
result, err := someFunction()
if err != nil {
    // 处理错误
}
```

#### 4. 流程控制 (`basics/controlflow.go`)
**核心概念：**
- if-else（可以在条件前初始化变量）
- for 循环（Go只有for，没有while）
- switch（不需要break）
- defer（延迟执行）

**常见模式：**
```go
// defer 常用于资源清理
file, _ := os.Open("file.txt")
defer file.Close()
```

### 第二阶段：面向对象 (2-3天)

#### 5. 结构体 (`advanced/structs.go`)
**核心概念：**
- 结构体定义
- 方法（值接收者 vs 指针接收者）
- 组合而非继承

**重要区别：**
```go
// 值接收者：不修改原对象
func (p Person) Method() {}

// 指针接收者：可以修改原对象
func (p *Person) Method() {}
```

#### 6. 接口 (`advanced/interfaces.go`)
**核心概念：**
- 接口定义
- 隐式实现（无需显式声明）
- 空接口 `interface{}`
- 类型断言

**设计哲学：**
- "接受接口，返回结构体"
- 接口应该小而专注

### 第三阶段：并发编程 (3-5天)

#### 7. Goroutines (`advanced/goroutines.go`)
**核心概念：**
- 使用 `go` 关键字启动协程
- WaitGroup 等待协程完成
- Mutex 保护共享资源

**最佳实践：**
```go
var wg sync.WaitGroup
wg.Add(1)
go func() {
    defer wg.Done()
    // 你的代码
}()
wg.Wait()
```

#### 8. Channels (`advanced/channels.go`)
**核心概念：**
- 创建channel：`make(chan Type)`
- 发送和接收：`ch <- value` 和 `value := <-ch`
- 带缓冲的channel
- select 语句
- 关闭channel

**并发模式：**
- 生产者-消费者
- 扇入扇出
- 超时控制

### 第四阶段：实战项目 (持续)

#### 9. Web服务器 (`examples/webserver.go`)
```bash
go run examples/webserver.go
# 访问 http://localhost:8080
```

**学到的技能：**
- HTTP路由处理
- JSON响应
- 查询参数解析

#### 10. 文件操作 (`examples/fileops.go`)
```bash
go run examples/fileops.go
```

**学到的技能：**
- 读写文件
- 目录操作
- 逐行读取
- 文件信息获取

## 🔧 练习建议

### 初级练习
1. **计算器**：创建一个支持加减乘除的计算器
2. **待办事项**：实现一个简单的待办事项管理器
3. **猜数字游戏**：随机生成数字，让用户猜测

### 中级练习
1. **JSON处理**：读取和写入JSON文件
2. **HTTP客户端**：调用公开的API并处理响应
3. **并发下载器**：使用goroutines并发下载多个文件

### 高级练习
1. **聊天服务器**：使用channels实现多人聊天
2. **爬虫**：并发抓取网页内容
3. **RESTful API**：完整的CRUD操作

## 📖 推荐学习资源

### 官方资源
- [Go官方文档](https://golang.org/doc/)
- [Go语言之旅](https://tour.golang.org/)
- [Effective Go](https://golang.org/doc/effective_go)

### 在线教程
- [Go by Example](https://gobyexample.com/)
- [Go语言中文网](https://studygolang.com/)

### 书籍推荐
- 《Go程序设计语言》（The Go Programming Language）
- 《Go语言实战》（Go in Action）
- 《Go并发编程实战》

## 💡 学习技巧

### 1. 每日编码
每天至少写30分钟Go代码，保持连续性

### 2. 阅读源码
阅读Go标准库源码，学习最佳实践

### 3. 动手实践
不要只看代码，一定要自己动手写

### 4. 解决问题
在 [LeetCode](https://leetcode.com/) 或 [Exercism](https://exercism.org/tracks/go) 上练习

### 5. 参与社区
- 关注 [r/golang](https://reddit.com/r/golang)
- 加入Go语言中文社区

## 🐛 常见错误

### 1. 未使用的变量或导入
Go不允许未使用的变量或导入包，使用 `_` 忽略不需要的值

### 2. 切片和数组混淆
```go
arr := [3]int{1,2,3}  // 数组，固定长度
slice := []int{1,2,3}  // 切片，动态长度
```

### 3. 忘记处理错误
Go的惯用做法是显式处理每个错误

### 4. Goroutine泄漏
确保每个goroutine都能正常结束

## 🎓 下一步

学完这些基础后，可以深入学习：

1. **测试**：`testing` 包和表驱动测试
2. **包管理**：Go Modules
3. **性能优化**：pprof 和 benchmark
4. **数据库**：database/sql 和 ORM
5. **Web框架**：Gin、Echo、Fiber
6. **微服务**：gRPC、Protocol Buffers

## 📝 学习检查清单

- [ ] 能够声明和使用变量、常量
- [ ] 理解各种数据类型的使用场景
- [ ] 能够编写和调用函数
- [ ] 掌握所有流程控制语句
- [ ] 能够定义结构体和方法
- [ ] 理解接口的概念和使用
- [ ] 能够使用goroutines实现并发
- [ ] 掌握channel的基本用法
- [ ] 能够创建简单的Web服务
- [ ] 会进行文件读写操作
- [ ] 能够独立完成小项目

加油！祝你学习愉快！🚀

