package main

import "fmt"

type contactInfo struct {
	email   string
	zipCode int
}

type person struct {
	firstName string
	lastName  string
	contact   contactInfo
}

func (p person) fullName() string {
	return p.firstName + " " + p.lastName
}

func (p *person) updateName(newFirstName string) {
	p.firstName = newFirstName
}

func (p person) print() {
	fmt.Printf("%+v\n", p)
}

func main() {
	// alex := person{
	// 	firstName: "Alex",
	// 	lastName:  "Anderson",
	// }
	// println(alex.firstName, alex.lastName)
	// println(alex.fullName())
	// fmt.Println(alex)
	// fmt.Printf("%+v", alex)

	jim := person{
		firstName: "Jim",
		lastName:  "Johnson",
		contact: contactInfo{
			email:   "jim@example.com",
			zipCode: 12345,
		},
	}
	fmt.Println(jim)
	jim.print()

	jim.updateName("Jimmy")
	jim.print()
}
