// package main

// import "fmt"

// func programOne() {
// 	fmt.Println("hello golang my learning")

// 	var name string = "Golang learning is my hobby"
// 	fmt.Println(name)

// 	var version = 1.18
// 	fmt.Println("Golang version is", version)

// 	var money int = 1000
// 	fmt.Println("I have", money, "dollars")

// 	var currency = 3489
// 	fmt.Println("I have", currency, "in my bank account")
// 	fmt.Println("-------------------------------")
// }

// func programTwo() {
// 	x := 1
// 	x++
// 	fmt.Println(x)
// }

// func programThree() {
// 	var x = 10
// 	var y = 20
// 	if x < y {
// 		fmt.Print("x is greater than y \n")
// 	} else {
// 		fmt.Print("x is less than y \n")
// 	}
// }

// func programfour() {
// 	var x = 20
// 	var y = 20
// 	if x == y {
// 		fmt.Println("x is equal to y")
// 	} else {
// 		fmt.Println("x is not equal to y")
// 	}
// }
// func main() {
// 	programOne()
// 	programTwo()
// 	programThree()
// 	programfour()
// }

package main

import "fmt"

func main() {
	var x float32 = 123.78
	var y float32 = 3.4e+38

	fmt.Printf("Type: %T, value: %v\n", x, x)
	fmt.Printf("Type: %T, value: %v\n", y, y)
	fmt.Println("-------------------------------")
	var txt1 string = "Hello!"
	var txt2 string = "Golang"
	fmt.Println("type of txt1 :", txt1)
	fmt.Println("Type of txt2 :", txt2)
	fmt.Println("-------------------------------")

	var arr1 = [3]int{1, 2, 3}
	fmt.Println("Type of arr1 :", arr1)
	fmt.Println("-------------------------------")

	var cars = []string{"BMW", "Audi", "Ford"}
	fmt.Println("Type of cars :", cars)
	fmt.Println("-------------------------------")
	cars[2] = "Toyota"
	fmt.Println("Updated cars :", cars)
	fmt.Println("-------------------------------")
	arr = []int{}
	arr1 = [3]int{1, 2, 3}
	fmt.Println(arr1)
	arr2 := [5]int{10, 20, 30, 40, 50}
	arr1 := [5]int{1: 10, 2: 40}
	fmt.Println(arr1)
}
