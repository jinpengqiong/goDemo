package basics

import "fmt"

// FunctionsDemo 演示函数的使用
func FunctionsDemo() {
	fmt.Println("--- 函数 ---")

	// 调用简单函数
	greet("小明")

	// 调用带返回值的函数
	sum := add(10, 20)
	fmt.Printf("10 + 20 = %d\n", sum)

	// 调用多返回值函数
	result, err := divide(10, 2)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		fmt.Printf("10 / 2 = %.2f\n", result)
	}

	// 调用可变参数函数
	total := sumAll(1, 2, 3, 4, 5)
	fmt.Printf("1+2+3+4+5 = %d\n", total)

	// 匿名函数
	square := func(x int) int {
		return x * x
	}
	fmt.Printf("5的平方 = %d\n", square(5))

	// 闭包
	counter := makeCounter()
	fmt.Printf("计数器: %d\n", counter())
	fmt.Printf("计数器: %d\n", counter())
	fmt.Printf("计数器: %d\n", counter())
}

// 简单函数
func greet(name string) {
	fmt.Printf("你好, %s!\n", name)
}

// 带返回值的函数
func add(a, b int) int {
	return a + b
}

// 多返回值函数
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("除数不能为0")
	}
	return a / b, nil
}

// 可变参数函数
func sumAll(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

// 闭包示例
func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

