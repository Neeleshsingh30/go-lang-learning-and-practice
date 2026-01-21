package main

import "fmt"

type person struct {
	fname string
	lname string
	age   int
}

type contact struct {
	email string
	phone string
}

type address struct {
	city    string
	country string
}

type employee struct {
	personInfo  person
	contactInfo contact
	addressInfo address
}

func main() {
	// var p1 person
	// p1.fname = "john"
	// p1.lname = "doe"
	// p1.age = 30

	// fmt.Println("First Name:", p1.fname)
	// fmt.Println("Last Name:", p1.lname)
	// fmt.Println("Age:", p1.age)

	// p2 := person{fname: "jane", lname: "smith", age: 25}
	// fmt.Println("First Name:", p2.fname)
	// fmt.Println("Last Name:", p2.lname)
	// fmt.Println("Age:", p2.age)

	// var p3 = new(person)
	// p3.fname = "alice"
	// p3.lname = "johnson"
	// p3.age = 28

	// fmt.Println("First Name:", p3.fname)
	// fmt.Println("Last Name:", p3.lname)
	// fmt.Println("Age:", p3.age)

	employee1 := employee{
		personInfo: person{
			fname: "michael",
			lname: "brown",
			age:   40,
		},
		contactInfo: contact{
			email: "michael.brown@example.com",
			phone: "123-456-7890",
		},
		addressInfo: address{
			city:    "New York",
			country: "USA",
		},
	}
	fmt.Println("Employee Details:", employee1)
}
