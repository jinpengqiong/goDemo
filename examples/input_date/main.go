package main

import (
	"fmt"
)

func inputDate() {
	var year, month, day int
	for {
		fmt.Print("请输入年: ")
		fmt.Scan(&year)

		fmt.Print("请输入月: ")
		fmt.Scan(&month)

		if month < 1 || month > 12 {
			fmt.Println("月份不正确!")
			continue
		}

		fmt.Print("请输入日: ")
		fmt.Scan(&day)

		fmt.Printf("您输入的日期是: %d年%d月%d日\n", year, month, day)
	}
}

func main() {
	inputDate()
}
