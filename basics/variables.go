package basics

import "fmt"

// VariablesDemo 演示变量和常量的使用
func VariablesDemo() {
	fmt.Println("--- 变量和常量 ---")

	// 变量声明方式1：使用var关键字
	var name string = "张三"
	var age int = 25

	// 变量声明方式2：类型推断
	var city = "北京"

	// 变量声明方式3：短声明（最常用）
	country := "中国"

	// 多变量声明
	var (
		height int     = 175
		weight float64 = 70.5
	)

	// 常量声明
	const PI = 3.14159
	const (
		StatusOK    = 200
		StatusError = 500
	)

	fmt.Printf("姓名: %s, 年龄: %d\n", name, age)
	fmt.Printf("城市: %s, 国家: %s\n", city, country)
	fmt.Printf("身高: %dcm, 体重: %.1fkg\n", height, weight)
	fmt.Printf("圆周率: %.5f\n", PI)
	fmt.Printf("状态码: OK=%d, Error=%d\n", StatusOK, StatusError)
}
