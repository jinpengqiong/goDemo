package basics

import "fmt"

// ControlFlowDemo 演示流程控制
func ControlFlowDemo() {
	fmt.Println("--- 流程控制 ---")

	// if-else语句
	age := 18
	if age >= 18 {
		fmt.Println("已成年")
	} else {
		fmt.Println("未成年")
	}

	// if with initialization
	if score := 85; score >= 90 {
		fmt.Println("优秀")
	} else if score >= 60 {
		fmt.Println("及格")
	} else {
		fmt.Println("不及格")
	}

	// for循环
	fmt.Print("for循环: ")
	for i := 1; i <= 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// while风格的for循环
	fmt.Print("while风格: ")
	j := 1
	for j <= 5 {
		fmt.Printf("%d ", j)
		j++
	}
	fmt.Println()

	// range遍历
	fruits := []string{"苹果", "香蕉", "橙子"}
	fmt.Print("range遍历: ")
	for index, fruit := range fruits {
		fmt.Printf("[%d]%s ", index, fruit)
	}
	fmt.Println()

	// switch语句
	day := 3
	switch day {
	case 1:
		fmt.Println("星期一")
	case 2:
		fmt.Println("星期二")
	case 3:
		fmt.Println("星期三")
	case 4, 5:
		fmt.Println("星期四或五")
	default:
		fmt.Println("周末")
	}

	// switch without expression
	temperature := 25
	switch {
	case temperature < 0:
		fmt.Println("冰冻")
	case temperature < 15:
		fmt.Println("寒冷")
	case temperature < 25:
		fmt.Println("凉爽")
	default:
		fmt.Println("温暖")
	}

	// defer语句
	fmt.Println("defer示例:")
	deferExample()
}

func deferExample() {
	defer fmt.Println("第三步: defer语句最后执行")
	fmt.Println("第一步: 正常执行")
	fmt.Println("第二步: 继续执行")
}
