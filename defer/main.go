package main

import "fmt"

func add(a, b int) int {
	return a + b
}
func main() {

	fmt.Println(("starting the program"))
	data := add(4, 5)
	fmt.Println(" Data is : ", data)
	defer fmt.Println("middle of the program")
	defer fmt.Println("last of the program")

}
