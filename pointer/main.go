package main

import "fmt"

func modifyvalue(val *int) {
	*val = *val + 10
}

func main() {
	//  declare a variable and pointer
	var num int = 2
	var ptr *int

	//  Initialize pointer with the address of num
	ptr = &num

	// Print values through the variable and pointer
	fmt.Println("Value of num:", num)
	fmt.Println("pointer contains address of num:", ptr)
	fmt.Println("Value at the address stored in pointer:", *ptr)

	// variable declaration and assignment on the same line
	data := "Neelesh"
	pointer := &data

	fmt.Println("value through pointer :", *pointer)

	// default
	var pointer2 *int = nil
	if pointer2 == nil {
		fmt.Println("pointer is nil or not assigned")
	}

	value := 30
	modifyvalue(&value)
	fmt.Println("value after modifyvalue function:", value)

}
