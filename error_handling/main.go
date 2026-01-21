package main

import "fmt"

// A function that divides two float64 numbers and handles division by zero

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("denominator must not be zero")
	}
	return a / b, nil
}

func main() {
	ans, _ := divide(10, 2)
	fmt.Println("The division is : ", ans)
	fmt.Println("---------------------------")
}
