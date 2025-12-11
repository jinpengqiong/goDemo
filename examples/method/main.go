package main

import "fmt"

type Person struct {
	Name string
	Age  int
}
type MethodUtils struct {
	a int
	b string
}

func (p Person) Speak() {
	fmt.Printf("Person Speak address: %p\n", &p)
}

func (p Person) Debug() {
	fmt.Printf("Person Debug address: %p\n", &p)
}

// 指针接收者方法 - 操作同一个对象
func (p *Person) SpeakPtr() {
	fmt.Printf("Person address (pointer receiver): %p\n", p)
}

func (p *Person) DebugPtr() {
	fmt.Printf("address (pointer receiver): %p\n", p)
}

func (m MethodUtils) generateArea() {
	for i := 0; i < 10; i++ {
		for j := 0; j < 8; j++ {
			fmt.Print("*")
		}
		fmt.Println()
	}
}

func main() {
	// Create a Person instance and use the method
	person := Person{Name: "Alice", Age: 30}
	fmt.Printf("\n=== 值接收者 (每次调用创建副本) ===\n")
	fmt.Printf("Original person address: %p\n", &person)
	person.Speak()
	person.Debug()

	fmt.Printf("\n=== 指针接收者 (操作同一个对象) ===\n")
	fmt.Printf("Original person address: %p\n", &person)
	person.SpeakPtr()
	person.DebugPtr()

	MethodUtils{}.generateArea()
}
