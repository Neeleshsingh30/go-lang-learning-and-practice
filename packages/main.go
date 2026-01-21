package main

import (
	"fmt"
	"math"
)

func PrintHello(ab string) string {
	// fmt.Println("Hello from PrintHello function!")
	return "Hello from PrintHello function! " + ab

}

// func randint(max int) int {
// 	fmt.Println("My favourite number: ", rand.Intn(max))
// 	return rand.Intn(max)
// }

// function for square root
func sqrtroot() {
	fmt.Println("Square root of 9 is: ", math.Sqrt(9))
	fmt.Printf("Now you have %g is Problems \n", math.Sqrt(7))
}

// function for PI

func pi() {
	fmt.Println("Value of PI is: ", math.Pi)
}

// Functions when two or more consecutive parameters are of the type int,
// you can omit the type name for all but the last parameter.
func add(a, b int) int {
	return a + b
}

// for addition
func addition(a, b int) int {
	return a + b
}

// for subtraction
func subs(a, b int) int {
	return a - b
}

// multiple functions can return multiple values
func swap(a string, b string) (string, string) {
	x, y := swap(a, b)
	fmt.Println("Inside swap function: ", x, y)
	return y, x
}

func swap2(a string, b string) (string, string) {
	return b, a
}

func findmax(i []int) int {
	max := 0
	for _, value := range i {
		if max < value {
			max = value
		}
	}
	return max
}

// main function
func main() {
	// calling find max function
	numbers := []int{10, 20, 5, 30, 15, 25, 40}
	maxValue := findmax(numbers)
	fmt.Println("max value is : ", maxValue)

	a := PrintHello("Neelesh")
	println(a)
	// for square root
	sqrtroot()
	// for PI
	pi()
	// for sum
	sum := add(20, 30)
	println("Sum is: ", sum)
	fmt.Println("sum is: ", sum)
	// for subtraction
	diff := subs(51, 19)
	fmt.Println("Difference is: ", diff)
	// for swapping
	// x, y := swap("singh", "anshu")
	// fmt.Println("Swapped values: ", x, y)
	a, b := swap("singh", "neelesh")
	// x, y = swap(x, y)
	fmt.Println("Swapped values: ", a, b)
	a, b = swap("baigane", "ankit")
	fmt.Println("Swapped values: ", a, b)
}
