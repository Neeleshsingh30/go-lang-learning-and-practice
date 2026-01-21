package main

import "fmt"

// A simple function that prints a message
func simpleFunction() {
	fmt.Println("This is a simple function")
}

// A function that adds two integers and returns the result
func add(a, b int) int {
	return a + b
}

func substract(a, b int) (result int) {
	result = a - b
	return result
}
func multiply(a, b int) int {
	return a * b

}

func divide(a, b int) float64 {
	return float64(a) / float64(b)
}

func main() {
	fmt.Println("hey, we are learning golang functions")
	fmt.Println("----------------------------")
	simpleFunction()
	fmt.Println("----------------------------")
	answer := add(10, 20)
	fmt.Println("The addition is", answer)
	fmt.Println("-----------------------------------")
	substraction := substract(30, 10)
	fmt.Println("The substraction is ", substraction)
	fmt.Println("-----------------------------------")
	multiplication := multiply(5, 6)
	fmt.Println("The multiplication is ", multiplication)
	fmt.Println("-----------------------------------")
	division := divide(64, 5)
	fmt.Println("The division is ", division)
	fmt.Println("-----------------------------------")
}
