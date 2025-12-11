package advanced

import (
	"fmt"
	"sync"
	"time"
)

// GoroutinesDemo 演示Goroutines的使用
func GoroutinesDemo() {
	fmt.Println("--- Goroutines并发 ---")

	// 基本的goroutine
	fmt.Println("1. 基本goroutine:")
	go sayHello("Goroutine")
	time.Sleep(100 * time.Millisecond) // 等待goroutine完成

	// 多个goroutine
	fmt.Println("\n2. 多个goroutine:")
	for i := 1; i <= 3; i++ {
		go printNumbers(i)
	}
	time.Sleep(500 * time.Millisecond)

	// 使用WaitGroup等待所有goroutine完成
	fmt.Println("\n3. 使用WaitGroup:")
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Printf("Worker %d 开始工作\n", id)
			time.Sleep(100 * time.Millisecond)
			fmt.Printf("Worker %d 完成工作\n", id)
		}(i)
	}

	wg.Wait()
	fmt.Println("所有worker完成")

	// 使用Mutex保护共享资源
	fmt.Println("\n4. 使用Mutex:")
	mutexExample()
}

func sayHello(name string) {
	fmt.Printf("Hello, %s!\n", name)
}

func printNumbers(id int) {
	for i := 1; i <= 3; i++ {
		fmt.Printf("Goroutine %d: %d\n", id, i)
		time.Sleep(50 * time.Millisecond)
	}
}

// 使用Mutex的示例
func mutexExample() {
	var counter int
	var mutex sync.Mutex
	var wg sync.WaitGroup

	// 启动多个goroutine增加counter
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				mutex.Lock()
				counter++
				mutex.Unlock()
			}
		}(i)
	}

	wg.Wait()
	fmt.Printf("最终计数: %d (应该是500)\n", counter)
}

