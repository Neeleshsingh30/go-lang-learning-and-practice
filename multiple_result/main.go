package main

import "fmt"

// multiple functions can return multiple values
func swap(a string, b string) (string, string) {
	return b, a
}

func main() {
	// swap("world", "hello")
	x, y := swap("world", "hello")
	fmt.Println(x, y)
}
