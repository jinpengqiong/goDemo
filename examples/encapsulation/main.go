package main

import (
	"fmt"
	"goDemo/examples/encapsulation/modal"
)

func main() {
	account := modal.NewAccount("name", "123", 100)
	fmt.Println(account)
}
