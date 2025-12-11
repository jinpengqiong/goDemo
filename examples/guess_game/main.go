package main

import (
	"fmt"
	"math/rand"
	"time"
)

// guessNumber 随机猜数游戏
func guessNumber() {
	// 创建随机数生成器
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	// 随机生成 1-100 的整数
	target := r.Intn(100) + 1
	maxAttempts := 10

	fmt.Println("=== 随机猜数游戏 ===")
	fmt.Printf("我已经想好了一个 1-100 之间的整数，你有 %d 次机会猜中它！\n", maxAttempts)

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		var guess int
		fmt.Printf("\n第 %d 次猜测，请输入你的数字: ", attempt)
		fmt.Scan(&guess)

		// 检查输入范围
		if guess < 1 || guess > 100 {
			fmt.Println("请输入 1-100 之间的数字！")
			attempt-- // 不计入尝试次数
			continue
		}

		// 判断猜测结果
		if guess == target {
			// 猜中了，根据尝试次数给出不同提示
			switch attempt {
			case 1:
				fmt.Println("🎉 恭喜你！你真是个天才！")
			case 2, 3:
				fmt.Println("👍 你很聪明，赶上我了！")
			case 4, 5, 6, 7, 8, 9:
				fmt.Println("😊 一般般")
			case 10:
				fmt.Println("😅 可算猜对啦")
			}
			fmt.Printf("正确答案是: %d\n", target)
			return
		} else if guess < target {
			fmt.Println("📈 太小了，再试试更大的数字")
		} else {
			fmt.Println("📉 太大了，再试试更小的数字")
		}
	}

	// 所有机会用完都没猜中
	fmt.Printf("\n😢 说你点啥好呢，正确答案是: %d\n", target)
}

func main() {
	guessNumber()

	// 询问是否再玩一次
	for {
		var playAgain string
		fmt.Print("\n是否再玩一次？(y/n): ")
		fmt.Scan(&playAgain)

		if playAgain == "y" || playAgain == "Y" {
			fmt.Println()
			guessNumber()
		} else {
			fmt.Println("谢谢游玩，再见！")
			break
		}
	}
}
