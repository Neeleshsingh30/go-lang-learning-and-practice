package main

import "fmt"

func split(sum int) (x, y int) {
	x = sum * 5  / 11
	y = sum - x
	return x, y

}
func main() {
	var sum int
	fmt.Println("enter your sum number :")
	fmt.Scan(&sum)
	x, y := split(sum)
	fmt.Println("Answer of X is", x, "and Y is", y)
}
