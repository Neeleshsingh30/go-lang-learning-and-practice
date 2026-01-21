package main

// import (
// 	"fmt"
// )

/*
this is a simple go program with two functions

	to demonstrate function creation and calling
*/
// func firstprogram() {
// 	fmt.Println("My First Go Program")
// 	fmt.Println("------------------------------")
// }

// // this is 2nd program
// func secondprogram() {
// 	fmt.Println("My Second Go Program") // this function prints second program message
// 	fmt.Println("------------------------------")
// }

// func variableExample() {
// 	x := 10
// 	y := 20
// 	sum := x + y
// 	fmt.Println("sum :", sum)
// 	fmt.Println("-------------------------------")
// }

// func PrintfExample() {
// 	var i = 15.5
// 	var txt = "Hello World!"

// 	fmt.Printf("%v\n", i)
// 	fmt.Printf("%#v\n", i)
// 	fmt.Printf("%v%%\n", i)
// 	fmt.Printf("%T\n", i)

// 	fmt.Printf("%v\n", txt)
// 	fmt.Printf("%#v\n", txt)
// 	fmt.Printf("%T\n", txt)
// }
// package main

import "fmt"

func dataTypesExample() {
	var a bool = true
	var b int = 42
	var c float64 = 3.14
	var d string = "Golanguage"

	fmt.Println("Boolean value:", a)
	fmt.Println("Integer value:", b)
	fmt.Println("Float value:", c)
	fmt.Println("String value:", d)
	fmt.Println("-------------------------------")
}

func main() {
	dataTypesExample()
}
