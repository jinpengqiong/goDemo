package main

import "fmt"

type student struct {
	name string
	age  int
}

type Pupil struct {
	student
	wareStyle string
}

type freshman struct {
	student
	wareStyle string
}

func (s *student) SetInfo(name string, age int) {
	s.name = name
	s.age = age
}

func (p *Pupil) showInfo() {
	fmt.Printf(" pupil name: %v, age: %v, wareStyle: %v \n", p.name, p.age, p.wareStyle)
}

func (p *Pupil) SetInfo(name string, age int, wareStyle string) {
	p.student.SetInfo(name, age)
	p.wareStyle = wareStyle
}

func (f *freshman) showInfo() {
	fmt.Printf(" freshman name: %v, age: %v, wareStyle: %v \n", f.name, f.age, f.wareStyle)
}

func (f *freshman) SetInfo(name string, age int, wareStyle string) {
	f.student.SetInfo(name, age)
	f.wareStyle = wareStyle
}

func main() {
	pupil := &Pupil{}
	pupil.SetInfo("pupil", 12, "pupil")
	pupil.showInfo()

	freshOne := &freshman{}
	freshOne.SetInfo("freshman", 18, "freshman")
	freshOne.showInfo()
}
