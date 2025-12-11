package main

import "fmt"

func ModifyUser(user map[string]map[string]string, name string) {
	if user[name] == nil {
		user[name] = make(map[string]string, 2)
		user[name]["pwd"] = "88888"
	}
	user[name]["pwd"] = "123456"
	user[name]["nickname"] = name
}

func main() {
	var a map[string]int
	// a = map[string]int{}
	a = make(map[string]int, 10)
	a["apple"] = 5
	a["orange"] = 2
	a["banana"] = 3
	// delete(a, "apple")
	// a = make(map[string]int)
	for k, v := range a {
		fmt.Printf("%s: %d\n", k, v)
	}
	fmt.Println(a, len(a))
	fmt.Println(a["apple"])

	students := make(map[string]map[string]string)
	ModifyUser(students, "apple")
	fmt.Println(students)
}
