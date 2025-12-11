package advanced

import (
	"fmt"
	"math"
)

// Shape 定义一个接口
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Circle 圆形
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Triangle 三角形
type Triangle struct {
	A, B, C float64 // 三边长
}

func (t Triangle) Area() float64 {
	// 使用海伦公式
	s := (t.A + t.B + t.C) / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}

func (t Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}

// printShapeInfo 接受任何实现了Shape接口的类型
func printShapeInfo(s Shape) {
	fmt.Printf("面积: %.2f, 周长: %.2f\n", s.Area(), s.Perimeter())
}

// Describer 另一个接口示例
type Describer interface {
	Describe() string
}

// Student 学生结构体
type Student struct {
	Name  string
	Grade int
}

func (s Student) Describe() string {
	return fmt.Sprintf("学生: %s, %d年级", s.Name, s.Grade)
}

// InterfacesDemo 演示接口的使用
func InterfacesDemo() {
	fmt.Println("--- 接口 ---")

	// 创建不同的形状
	circle := Circle{Radius: 5}
	triangle := Triangle{A: 3, B: 4, C: 5}

	// 接口的多态性
	fmt.Println("圆形:")
	printShapeInfo(circle)

	fmt.Println("三角形:")
	printShapeInfo(triangle)

	// 接口切片
	shapes := []Shape{
		Circle{Radius: 3},
		Triangle{A: 6, B: 8, C: 10},
		Circle{Radius: 7},
	}

	fmt.Println("\n遍历所有形状:")
	for i, shape := range shapes {
		fmt.Printf("形状%d - ", i+1)
		printShapeInfo(shape)
	}

	// 另一个接口示例
	student := Student{Name: "小明", Grade: 3}
	fmt.Printf("\n%s\n", student.Describe())

	// 空接口示例
	var any interface{}
	any = 42
	fmt.Printf("空接口存储整数: %v\n", any)
	any = "Hello"
	fmt.Printf("空接口存储字符串: %v\n", any)

	// 类型断言
	var i interface{} = "Hello, Go!"
	str, ok := i.(string)
	if ok {
		fmt.Printf("类型断言成功: %s\n", str)
	}
}

