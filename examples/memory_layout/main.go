package main

import (
	"fmt"
	"unsafe"
)

func main() {
	// 示例1: 基本类型变量
	var num int = 42
	fmt.Printf("变量 num 的值: %d\n", num)
	fmt.Printf("变量 num 的内存地址: %p\n", &num)
	fmt.Printf("变量 num 占用的字节数: %d\n\n", unsafe.Sizeof(num))

	// 示例2: 指针变量
	var ptr *int = &num
	fmt.Printf("指针变量 ptr 的值(存储的地址): %p\n", ptr)
	fmt.Printf("指针变量 ptr 自身的地址: %p\n", &ptr)
	fmt.Printf("指针变量 ptr 占用的字节数: %d\n\n", unsafe.Sizeof(ptr))

	// 示例3: 字符串变量
	var str string = "Hello"
	fmt.Printf("字符串 str 的值: %s\n", str)
	fmt.Printf("字符串 str 的地址: %p\n", &str)
	fmt.Printf("字符串 str 占用的字节数: %d\n", unsafe.Sizeof(str))

	// 字符串在内存中的结构（包含指针和长度）
	type stringStruct struct {
		data uintptr
		len  int
	}
	strHeader := (*stringStruct)(unsafe.Pointer(&str))
	fmt.Printf("字符串底层数据指针: 0x%x\n", strHeader.data)
	fmt.Printf("字符串长度: %d\n\n", strHeader.len)

	// 示例4: 切片变量
	slice := []int{1, 2, 3, 4, 5}
	fmt.Printf("切片 slice 的值: %v\n", slice)
	fmt.Printf("切片 slice 的地址: %p\n", &slice)
	fmt.Printf("切片 slice 占用的字节数: %d\n", unsafe.Sizeof(slice))
	fmt.Printf("切片底层数组的地址: %p\n", slice)
	fmt.Printf("切片底层数组第一个元素的地址: %p\n\n", &slice[0])

	// 示例5: 结构体变量
	type Person struct {
		Name string
		Age  int
	}
	person := Person{Name: "Alice", Age: 30}
	fmt.Printf("结构体 person 的值: %+v\n", person)
	fmt.Printf("结构体 person 的地址: %p\n", &person)
	fmt.Printf("结构体 person.Name 的地址: %p\n", &person.Name)
	fmt.Printf("结构体 person.Age 的地址: %p\n", &person.Age)
	fmt.Printf("结构体 person 占用的字节数: %d\n\n", unsafe.Sizeof(person))

	// 示例6: 演示变量名在编译后不存在
	fmt.Println("=== 重要说明 ===")
	fmt.Println("变量名（如 num, ptr, str）只在源代码和编译时存在")
	fmt.Println("编译后的二进制文件中，只有内存地址和值")
	fmt.Println("调试符号表可能保留变量名，但这是可选的")
}
