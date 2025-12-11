# Go语言快速参考手册

## 🚀 常用命令

```bash
# 运行程序
go run main.go
go run examples/webserver.go

# 编译程序
go build -o myapp main.go

# 格式化代码
go fmt ./...

# 下载依赖
go mod tidy

# 运行测试
go test ./...

# 查看文档
go doc fmt.Println
```

## 📝 语法速查

### 变量声明
```go
var name string = "张三"        // 完整声明
var age = 25                   // 类型推断
city := "北京"                 // 短声明（常用）
const PI = 3.14                // 常量
```

### 数据类型
```go
// 基本类型
bool, string
int, int8, int16, int32, int64
uint, uint8, uint16, uint32, uint64
float32, float64

// 复合类型
[3]int              // 数组
[]int               // 切片
map[string]int      // 映射
*int                // 指针
```

### 函数
```go
// 基本函数
func add(a, b int) int {
    return a + b
}

// 多返回值
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("除数为0")
    }
    return a / b, nil
}

// 可变参数
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}
```

### 控制流
```go
// if-else
if x > 0 {
    // ...
} else if x < 0 {
    // ...
} else {
    // ...
}

// for循环
for i := 0; i < 10; i++ {
    // ...
}

// while风格
for condition {
    // ...
}

// 无限循环
for {
    // ...
    break
}

// range遍历
for index, value := range slice {
    // ...
}

// switch
switch day {
case 1:
    fmt.Println("Monday")
case 2, 3:
    fmt.Println("Tuesday or Wednesday")
default:
    fmt.Println("Other")
}
```

### 结构体
```go
// 定义
type Person struct {
    Name string
    Age  int
}

// 创建
p1 := Person{Name: "张三", Age: 25}
p2 := Person{"李四", 30}
p3 := new(Person)

// 方法（值接收者）
func (p Person) Greet() {
    fmt.Printf("Hello, %s\n", p.Name)
}

// 方法（指针接收者，可修改）
func (p *Person) HaveBirthday() {
    p.Age++
}
```

### 接口
```go
// 定义接口
type Shape interface {
    Area() float64
}

// 实现接口（隐式）
type Circle struct {
    Radius float64
}

func (c Circle) Area() float64 {
    return 3.14 * c.Radius * c.Radius
}

// 使用接口
func printArea(s Shape) {
    fmt.Println(s.Area())
}
```

### 错误处理
```go
// 返回错误
func doSomething() error {
    return errors.New("出错了")
}

// 处理错误
result, err := doSomething()
if err != nil {
    log.Fatal(err)
    return
}
```

### Goroutines
```go
// 启动goroutine
go func() {
    // 并发执行的代码
}()

// 使用WaitGroup
var wg sync.WaitGroup
wg.Add(1)
go func() {
    defer wg.Done()
    // 工作内容
}()
wg.Wait()

// 使用Mutex
var mu sync.Mutex
mu.Lock()
// 临界区代码
mu.Unlock()
```

### Channels
```go
// 创建channel
ch := make(chan int)        // 无缓冲
ch := make(chan int, 10)    // 带缓冲

// 发送和接收
ch <- value      // 发送
value := <-ch    // 接收

// 关闭channel
close(ch)

// range遍历
for value := range ch {
    // ...
}

// select
select {
case msg1 := <-ch1:
    // ...
case msg2 := <-ch2:
    // ...
case <-time.After(1 * time.Second):
    // 超时
default:
    // 非阻塞
}
```

### 文件操作
```go
// 写入文件
os.WriteFile("file.txt", []byte("content"), 0644)

// 读取文件
content, err := os.ReadFile("file.txt")

// 打开文件
file, err := os.Open("file.txt")
defer file.Close()

// 追加写入
file, err := os.OpenFile("file.txt", os.O_APPEND|os.O_WRONLY, 0644)
file.WriteString("new content\n")
```

### HTTP服务器
```go
// 简单服务器
http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello, World!")
})
http.ListenAndServe(":8080", nil)

// 获取查询参数
name := r.URL.Query().Get("name")

// 返回JSON
w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(data)
```

### 常用包
```go
import (
    "fmt"           // 格式化I/O
    "strings"       // 字符串操作
    "time"          // 时间和日期
    "os"            // 操作系统功能
    "io"            // I/O操作
    "net/http"      // HTTP客户端和服务器
    "encoding/json" // JSON编解码
    "sync"          // 同步原语
    "errors"        // 错误处理
)
```

## 🎯 最佳实践

### 1. 命名规范
- 包名：小写，简短，不使用下划线
- 变量/函数：驼峰命名 `myVariable`
- 导出：首字母大写 `PublicFunction`
- 私有：首字母小写 `privateFunction`

### 2. 错误处理
```go
// ✅ 好的做法
if err != nil {
    return err
}

// ❌ 不好的做法
_ = someFunction() // 忽略错误
```

### 3. defer使用
```go
file, err := os.Open("file.txt")
if err != nil {
    return err
}
defer file.Close() // 确保资源释放
```

### 4. 接口设计
```go
// ✅ 小接口
type Reader interface {
    Read(p []byte) (n int, err error)
}

// ❌ 大接口（通常不推荐）
type Everything interface {
    Read()
    Write()
    Close()
    Flush()
    // ...
}
```

### 5. 并发安全
```go
// 使用channel通信
ch := make(chan int)
go func() { ch <- data }()
result := <-ch

// 使用mutex保护
var mu sync.Mutex
mu.Lock()
sharedData = newValue
mu.Unlock()
```

## 💡 常见模式

### 选项模式（Options Pattern）
```go
type Options struct {
    Timeout time.Duration
    Retries int
}

type Option func(*Options)

func WithTimeout(d time.Duration) Option {
    return func(o *Options) {
        o.Timeout = d
    }
}

func NewClient(opts ...Option) *Client {
    options := &Options{
        Timeout: 30 * time.Second,
        Retries: 3,
    }
    for _, opt := range opts {
        opt(options)
    }
    return &Client{options: options}
}
```

### 工厂模式
```go
type Database interface {
    Connect() error
}

func NewDatabase(dbType string) Database {
    switch dbType {
    case "mysql":
        return &MySQL{}
    case "postgres":
        return &PostgreSQL{}
    default:
        return nil
    }
}
```

### 单例模式
```go
var (
    instance *Singleton
    once     sync.Once
)

func GetInstance() *Singleton {
    once.Do(func() {
        instance = &Singleton{}
    })
    return instance
}
```

## 🔍 调试技巧

```go
// 打印变量
fmt.Printf("value: %v\n", value)
fmt.Printf("value: %+v\n", struct) // 结构体字段名
fmt.Printf("value: %#v\n", value)  // Go语法表示

// 打印类型
fmt.Printf("type: %T\n", value)

// 断言panic位置
panic("something went wrong")

// 延迟函数捕获panic
defer func() {
    if r := recover(); r != nil {
        fmt.Println("Recovered:", r)
    }
}()
```

## 📊 性能优化提示

1. **使用指针避免复制大结构体**
2. **预分配切片容量** `make([]int, 0, 100)`
3. **使用sync.Pool复用对象**
4. **避免不必要的字符串拼接，使用strings.Builder**
5. **使用context控制超时和取消**

---

需要更多信息？查看 [LEARNING_GUIDE.md](./LEARNING_GUIDE.md) 获取详细学习路径！

