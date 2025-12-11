package advanced

import (
	"fmt"
	"time"
)

// ChannelsDemo 演示Channel的使用
func ChannelsDemo() {
	fmt.Println("--- Channels通道 ---")

	// 基本的channel
	fmt.Println("1. 基本channel:")
	messages := make(chan string)

	go func() {
		messages <- "Hello from goroutine"
	}()

	msg := <-messages
	fmt.Println("收到消息:", msg)

	// 带缓冲的channel
	fmt.Println("\n2. 带缓冲的channel:")
	bufferedChan := make(chan int, 3)
	bufferedChan <- 1
	bufferedChan <- 2
	bufferedChan <- 3

	fmt.Println("接收:", <-bufferedChan)
	fmt.Println("接收:", <-bufferedChan)
	fmt.Println("接收:", <-bufferedChan)

	// channel同步
	fmt.Println("\n3. Channel同步:")
	done := make(chan bool)

	go worker(1, done)
	<-done // 等待goroutine完成

	// channel方向
	fmt.Println("\n4. Channel方向:")
	pings := make(chan string, 1)
	pongs := make(chan string, 1)

	ping(pings, "传递的消息")
	pong(pings, pongs)

	fmt.Println("最终收到:", <-pongs)

	// select语句
	fmt.Println("\n5. Select语句:")
	selectExample()

	// 关闭channel
	fmt.Println("\n6. 关闭channel和range:")
	jobs := make(chan int, 5)

	go func() {
		for i := 1; i <= 5; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	for job := range jobs {
		fmt.Printf("处理任务: %d\n", job)
	}
}

func worker(id int, done chan bool) {
	fmt.Printf("Worker %d 开始工作\n", id)
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("Worker %d 完成\n", id)
	done <- true
}

// ping 只能发送的channel
func ping(pings chan<- string, msg string) {
	pings <- msg
}

// pong 从一个channel接收，向另一个发送
func pong(pings <-chan string, pongs chan<- string) {
	msg := <-pings
	pongs <- msg
}

func selectExample() {
	c1 := make(chan string)
	c2 := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		c1 <- "消息1"
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		c2 <- "消息2"
	}()

	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-c1:
			fmt.Println("收到", msg1)
		case msg2 := <-c2:
			fmt.Println("收到", msg2)
		case <-time.After(300 * time.Millisecond):
			fmt.Println("超时")
		}
	}
}

