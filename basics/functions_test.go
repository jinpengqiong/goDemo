package basics

import (
	"fmt"
	"testing"
)

// TestAdd 测试add函数
func TestAdd(t *testing.T) {
	// 表驱动测试
	tests := []struct {
		name     string
		a, b     int
		expected int
	}{
		{"正数相加", 2, 3, 5},
		{"负数相加", -1, -2, -3},
		{"正负数相加", 5, -3, 2},
		{"零值相加", 0, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := add(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("add(%d, %d) = %d; 期望 %d", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

// TestDivide 测试divide函数
func TestDivide(t *testing.T) {
	// 测试正常情况
	result, err := divide(10, 2)
	if err != nil {
		t.Errorf("divide(10, 2) 返回错误: %v", err)
	}
	if result != 5.0 {
		t.Errorf("divide(10, 2) = %.2f; 期望 5.00", result)
	}

	// 测试除以零的情况
	_, err = divide(10, 0)
	if err == nil {
		t.Error("divide(10, 0) 应该返回错误，但没有返回")
	}
}

// TestSumAll 测试sumAll函数
func TestSumAll(t *testing.T) {
	tests := []struct {
		name     string
		numbers  []int
		expected int
	}{
		{"空切片", []int{}, 0},
		{"单个数字", []int{5}, 5},
		{"多个数字", []int{1, 2, 3, 4, 5}, 15},
		{"包含负数", []int{-1, 2, -3, 4}, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sumAll(tt.numbers...)
			if result != tt.expected {
				t.Errorf("sumAll(%v) = %d; 期望 %d", tt.numbers, result, tt.expected)
			}
		})
	}
}

// BenchmarkAdd 基准测试
func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		add(100, 200)
	}
}

// BenchmarkSumAll 基准测试可变参数函数
func BenchmarkSumAll(b *testing.B) {
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	b.ResetTimer() // 重置计时器
	for i := 0; i < b.N; i++ {
		sumAll(numbers...)
	}
}

// ExampleAdd 示例测试（会出现在文档中）
func ExampleAdd() {
	result := add(2, 3)
	fmt.Println(result)
	// Output: 5
}

