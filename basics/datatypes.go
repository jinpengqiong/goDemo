package basics

import "fmt"

// DataTypesDemo 演示Go语言的基本数据类型
func DataTypesDemo() {
	fmt.Println("--- 数据类型 ---")

	// 布尔类型
	var isActive bool = true
	fmt.Printf("布尔值: %v\n", isActive)

	// 整数类型
	var num int = 42
	var num8 int8 = 127
	var num64 int64 = 9223372036854775807
	fmt.Printf("整数: %d, %d, %d\n", num, num8, num64)

	// 浮点数
	var pi float32 = 3.14
	var e float64 = 2.718281828
	fmt.Printf("浮点数: %.2f, %.9f\n", pi, e)

	// 字符串
	var message string = "Hello, Go!"
	multiLine := `这是一个
多行字符串
示例`
	fmt.Printf("字符串: %s\n", message)
	fmt.Printf("多行字符串:\n%s\n", multiLine)

	// 数组
	var arr [3]int = [3]int{1, 2, 3}
	fmt.Printf("数组: %v\n", arr)

	// 切片（动态数组）
	slice := []string{"苹果", "香蕉", "橙子"}
	slice = append(slice, "葡萄")
	fmt.Printf("切片: %v, 长度: %d\n", slice, len(slice))

	// Map（字典）
	scores := map[string]int{
		"数学": 95,
		"英语": 88,
		"物理": 92,
	}
	scores["化学"] = 90
	fmt.Printf("Map: %v\n", scores)

	// 指针
	x := 10
	ptr := &x
	fmt.Printf("指针: 值=%d, 地址=%p, 通过指针访问=%d\n", x, ptr, *ptr)
}
