package main

import "fmt"

func fbn(n int) []uint {
	slice := make([]uint, n)
	if n == 1 || n == 2 {
		return []uint{1}
	}
	slice[0] = 1
	slice[1] = 1
	for i := 2; i < n; i++ {
		slice[i] = slice[i-1] + slice[i-2]
	}
	return slice
}

func bubbleSort(slice []int) []int {
	for i := 0; i < len(slice); i++ {
		for j := 0; j < len(slice)-i-1; j++ {
			if slice[j] > slice[j+1] {
				slice[j], slice[j+1] = slice[j+1], slice[j]
			}
		}
	}
	return slice
}
func main() {
	intArr := []int{1, 2, 3, 4, 5}
	intSlice := intArr[1:3]
	instSlice2 := make([]int, 2, 10)
	fmt.Println(intArr)
	fmt.Println(intSlice)
	fmt.Printf("%T, %p\n", intSlice, &intSlice)
	fmt.Printf("%T, %p\n", instSlice2, &instSlice2)
	fmt.Println(fbn(50))
	fmt.Println(bubbleSort([]int{56, 45, 34, 23, 12}))
}
