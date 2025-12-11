# Go语言练习题

## 📝 基础练习

### 练习1：变量和数据类型
创建一个程序，实现以下功能：
1. 声明你的姓名、年龄、身高变量
2. 创建一个切片存储你的3个爱好
3. 创建一个map存储3门课程的分数
4. 打印所有信息

<details>
<summary>💡 提示</summary>

```go
name := "你的名字"
hobbies := []string{"阅读", "编程", "运动"}
scores := map[string]int{"数学": 90}
```
</details>

---

### 练习2：函数练习
编写以下函数：
1. `isEven(n int) bool` - 判断是否为偶数
2. `factorial(n int) int` - 计算阶乘
3. `fibonacci(n int) int` - 返回第n个斐波那契数
4. `swap(a, b int) (int, int)` - 交换两个数

<details>
<summary>💡 提示</summary>

```go
func isEven(n int) bool {
    return n%2 == 0
}
```
</details>

---

### 练习3：流程控制
编写一个程序：
1. 使用for循环打印1-100中的所有质数
2. 使用switch判断分数等级（90+优秀，80+良好，60+及格，其他不及格）
3. 使用range遍历一个字符串切片并打印索引和值

<details>
<summary>💡 提示</summary>

质数判断：从2到sqrt(n)遍历，如果能整除则不是质数
</details>

---

## 🚀 进阶练习

### 练习4：结构体和方法
创建一个学生管理系统：
1. 定义Student结构体（姓名、年龄、成绩）
2. 实现方法：
   - `IsPass() bool` - 判断是否及格（60分以上）
   - `GetGrade() string` - 返回等级（A/B/C/D/F）
   - `UpdateScore(score int)` - 更新分数
3. 创建3个学生并测试所有方法

<details>
<summary>💡 示例代码框架</summary>

```go
type Student struct {
    Name  string
    Age   int
    Score int
}

func (s Student) IsPass() bool {
    // 你的实现
}

func (s *Student) UpdateScore(score int) {
    // 你的实现
}
```
</details>

---

### 练习5：接口练习
创建一个几何图形计算程序：
1. 定义接口 `Shape`，包含方法：`Area()` 和 `Perimeter()`
2. 实现以下结构体并满足接口：
   - `Rectangle`（长方形）
   - `Circle`（圆形）
   - `Square`（正方形）
3. 编写函数 `PrintShapeInfo(s Shape)` 打印图形信息
4. 创建一个Shape切片，存储不同图形并遍历打印

<details>
<summary>💡 提示</summary>

圆周率可以使用 `math.Pi`
</details>

---

### 练习6：错误处理
编写一个安全的除法计算器：
1. 实现 `safeDivide(a, b float64) (float64, error)`
2. 当除数为0时返回错误
3. 编写主函数测试各种情况
4. 使用自定义错误类型

<details>
<summary>💡 自定义错误示例</summary>

```go
type DivisionError struct {
    Dividend float64
    Divisor  float64
}

func (e *DivisionError) Error() string {
    return fmt.Sprintf("cannot divide %.2f by %.2f", e.Dividend, e.Divisor)
}
```
</details>

---

## 🔥 并发练习

### 练习7：Goroutines基础
1. 创建10个goroutines，每个打印自己的编号
2. 使用WaitGroup确保所有goroutine完成后主程序才退出
3. 实现一个计数器，多个goroutine并发增加计数（使用Mutex保护）

<details>
<summary>💡 提示</summary>

```go
var wg sync.WaitGroup
var mu sync.Mutex
var counter int

for i := 0; i < 10; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        // 你的代码
    }(i)
}
wg.Wait()
```
</details>

---

### 练习8：Channels实战
实现一个生产者-消费者模式：
1. 生产者goroutine生成1-100的数字发送到channel
2. 消费者goroutine从channel接收并打印数字
3. 使用带缓冲的channel（缓冲大小为10）
4. 确保所有数字都被处理

<details>
<summary>💡 提示</summary>

- 生产者完成后要关闭channel
- 消费者使用range遍历channel
</details>

---

### 练习9：Select实战
实现一个超时控制的数据获取：
1. 创建一个模拟慢速数据源的函数（使用time.Sleep）
2. 使用select实现超时控制（1秒超时）
3. 如果超时，打印超时消息；否则打印数据

<details>
<summary>💡 提示</summary>

```go
select {
case data := <-dataChan:
    // 处理数据
case <-time.After(1 * time.Second):
    // 超时处理
}
```
</details>

---

## 💼 项目练习

### 练习10：任务队列
实现一个简单的任务队列系统：
- 可以添加任务（Task包含ID和内容）
- 使用多个worker并发处理任务
- 统计完成的任务数量
- 优雅关闭（等待所有任务完成）

**要求：**
- 使用channels传递任务
- 使用WaitGroup等待workers
- 使用Mutex保护共享状态

---

### 练习11：简单的HTTP API
创建一个待办事项API：
- `GET /todos` - 获取所有待办事项
- `POST /todos` - 添加新待办
- `GET /todos/:id` - 获取指定待办
- `DELETE /todos/:id` - 删除待办

**要求：**
- 使用结构体存储待办事项
- 返回JSON格式数据
- 实现基本的错误处理

---

### 练习12：文件处理工具
编写一个文本文件分析工具：
1. 读取文本文件
2. 统计：
   - 总行数
   - 总字数
   - 不同单词数量
   - 最常见的10个单词
3. 将结果写入新文件

**要求：**
- 处理大文件（逐行读取）
- 错误处理
- 支持命令行参数

---

### 练习13：并发网页下载器
实现一个并发下载工具：
1. 从文件读取URL列表
2. 并发下载所有URL的内容
3. 保存到本地文件
4. 显示下载进度
5. 处理下载失败的情况

**要求：**
- 限制并发数量（最多5个）
- 使用context控制超时
- 错误处理和重试机制

---

## 🎯 挑战练习

### 练习14：并发爬虫
编写一个网页爬虫：
- 从起始URL开始
- 提取页面中的所有链接
- 并发访问这些链接（深度限制为2）
- 统计访问的总页面数
- 避免重复访问同一URL

---

### 练习15：聊天服务器
实现一个简单的TCP聊天服务器：
- 支持多客户端连接
- 广播消息给所有客户端
- 显示用户加入/离开消息
- 支持私聊功能

---

### 练习16：缓存系统
实现一个内存缓存系统：
- 支持Set/Get/Delete操作
- 实现过期时间（TTL）
- 并发安全
- LRU淘汰策略（可选）

---

## 📚 学习建议

### 每日练习计划
- **第1-3天**：完成练习1-3（基础）
- **第4-7天**：完成练习4-6（进阶）
- **第8-12天**：完成练习7-9（并发）
- **第13-20天**：完成练习10-13（项目）
- **第21-30天**：完成练习14-16（挑战）

### 检查标准
✅ 代码能正确运行
✅ 有适当的错误处理
✅ 使用go fmt格式化
✅ 添加必要的注释
✅ 遵循Go的命名规范

### 扩展思考
- 如何让代码更高效？
- 如何处理边界情况？
- 如何让代码更易于测试？
- 如何改进用户体验？

---

💪 加油！完成这些练习后，你将对Go语言有深入的理解！

有问题？查看：
- [README.md](./README.md) - 项目说明
- [LEARNING_GUIDE.md](./LEARNING_GUIDE.md) - 学习指南
- [QUICK_REFERENCE.md](./QUICK_REFERENCE.md) - 快速参考

