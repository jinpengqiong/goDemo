package main

import "fmt"

// isPrime 判断一个数是否为素数
func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	// 只需检查到 sqrt(n)
	for i := 3; i*i <= n; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

// printPrimes 输出 100 以内的所有素数，每行显示 5 个，并求和
func printPrimes() {
	fmt.Println("=== 100 以内的所有素数 ===")

	primes := []int{}
	sum := 0

	// 找出所有素数
	for i := 2; i <= 100; i++ {
		if isPrime(i) {
			primes = append(primes, i)
			sum += i
		}
	}

	// 每行显示 5 个
	for i, prime := range primes {
		fmt.Printf("%4d", prime)

		// 每 5 个换行，或者是最后一个
		if (i+1)%5 == 0 || i == len(primes)-1 {
			fmt.Println()
		}
	}

	fmt.Printf("\n素数总个数: %d\n", len(primes))
	fmt.Printf("素数总和: %d\n", sum)
}

func main() {
	printPrimes()
}
