package main

import (
	"encode/json";
	"fmt"
)

// 定义两个接口
type Scaler interface {
	Scale(factor float64)
}

type Measurer interface {
	Area() float64
}

// 组合接口
type ShapeScaler interface {
	Scaler
	Measurer
}

type Rectangle struct {
	Width, Height float64
}

// 值接收者方法
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// 指针接收者方法
func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

// 具有两个接口参数的方法
func ScaleAndMeasure(scaler Scaler, measurer Measurer, factor float64) float64 {
	// 使用第一个接口进行缩放
	scaler.Scale(factor)
	// 使用第二个接口获取面积
	return measurer.Area()
}

// 使用组合接口的方法
func ProcessShape(shape ShapeScaler, factor float64) float64 {
	shape.Scale(factor)
	return shape.Area()
}

func test() {
	defer func (){
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()
	n1 := 20
	n2 := 0
	n3 := n1 / n2
	fmt.Println("test", n3)
}

func main() {
	rect := Rectangle{Width: 10, Height: 5}

	// 调用值接收者方法
	fmt.Printf("面积: %.2f\n", rect.Area())

	// 调用指针接收者方法
	rect.Scale(2)
	fmt.Printf("缩放后面积: %.2f\n", rect.Area())

	// 使用具有两个接口参数的方法
	originalArea := rect.Area()
	newArea := ScaleAndMeasure(&rect, rect, 1.5)
	fmt.Printf("原始面积: %.2f, 缩放1.5倍后面积: %.2f\n", originalArea, newArea)

	// 使用组合接口的方法
	finalArea := ProcessShape(&rect, 2)
	fmt.Printf("使用组合接口缩放2倍后面积: %.2f\n", finalArea)

	n1 := new(int)
	fmt.Printf("%p\n %T\n %v\n", n1, n1, *n1)
	test()
}
