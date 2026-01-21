package main

import "fmt"

func main() {
	// fmt.Println(split())
	var name string
	var age int

	fmt.Println("enter your name:")
	fmt.Scan(&name)

	fmt.Println("enter your age:")
	fmt.Scan(&age)

	fmt.Println("Your name is :", name)
	fmt.Println("Your age is :", age)

	fmt.Println("Hello", name, "you are", age, "years old")

}
