package main

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	name string
	age  int
}

type Animal struct {
	AnimalType string `json:"animalType"`
	Age        int    `json:"age"`
	Power      int    `json:"power"`
}

func main() {
	person1 := Person{
		name: "jinjin",
		age:  42,
	}
	var person2 Person = Person{
		name: "jinjin",
		age:  42,
	}
	var person3 *Person = &Person{
		name: "jinjin",
		age:  42,
	}
	var person4 = new(Person)
	person4.name = "Lilei"
	(*person4).name = "zhengzheng"
	person4.age = 20

	cat := Animal{
		AnimalType: "mammal",
		Age:        2,
		Power:      10,
	}

	catJson, error := json.Marshal(cat)
	if error != nil {
		fmt.Println("json failed")
		return
	}

	fmt.Println(person1)
	fmt.Println(person2)
	fmt.Println(*person3)
	fmt.Println(*person4)
	fmt.Printf("cat json data %v \n", string(catJson))
}
