package advanced

import "fmt"

// Person 定义一个结构体
type Person struct {
	Name string
	Age  int
	City string
}

// Greet 为Person定义方法
func (p Person) Greet() {
	fmt.Printf("你好，我是%s，来自%s，今年%d岁\n", p.Name, p.City, p.Age)
}

// HaveBirthday 修改结构体的方法（使用指针接收者）
func (p *Person) HaveBirthday() {
	p.Age++
	fmt.Printf("%s过生日了！现在%d岁\n", p.Name, p.Age)
}

// Rectangle 矩形结构体
type Rectangle struct {
	Width  float64
	Height float64
}

// Area 计算面积
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Perimeter 计算周长
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// StructsDemo 演示结构体的使用
func StructsDemo() {
	fmt.Println("--- 结构体 ---")

	// 创建结构体实例
	person1 := Person{
		Name: "张三",
		Age:  25,
		City: "北京",
	}

	// 调用方法
	person1.Greet()
	person1.HaveBirthday()

	// 另一种创建方式
	person2 := Person{"李四", 30, "上海"}
	person2.Greet()

	// 使用new创建（返回指针）
	person3 := new(Person)
	person3.Name = "王五"
	person3.Age = 28
	person3.City = "广州"
	person3.Greet()

	// 矩形示例
	rect := Rectangle{Width: 10, Height: 5}
	fmt.Printf("矩形: 宽=%.1f, 高=%.1f\n", rect.Width, rect.Height)
	fmt.Printf("面积: %.2f, 周长: %.2f\n", rect.Area(), rect.Perimeter())
}

