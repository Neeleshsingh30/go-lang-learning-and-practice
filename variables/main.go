// // package main

// // import "fmt"

// // var i string

// // var java int
// // var python int
// // var Is_active bool

// // func main() {
// // 	var i string
// // 	var python int
// // 	var java int
// // 	var Is_active bool
// // 	fmt.Print(i, python, java, Is_active)
// // }

// package main

// import "fmt"

// var x int
// var y float64

// func add(a int, b int) int {
// 	return a + b
// }

// func main() {
// 	// var Myname string = "neelesh"
// 	// fmt.Println("name is :", Myname)
// 	// // shortest way to declare variable
// 	// age := 24
// 	// fmt.Println("age is :", age)
// 	var a, b, c, d int = 1, 2, 3, 4
// 	fmt.Println("values are a = ", a, "b = ", b, "c = ", c, "d = ", d)
// 	var name string = "cartoon network shows"
// 	fmt.Println("cartoon network shows are :", name)
// 	x := 100
// 	fmt.Println("value of x is :", x)
// 	const pi = 3.14
// 	fmt.Println("value of pi is :", pi)
// 	var y float64 = float64(x)
// 	fmt.Println("value of y is :", y)
// 	var sum int = add(10, 20)
// 	fmt.Println("Sum is :", sum)

// }

package main

var spriderman string
var ironman string
var captainamerica string

func main() {
	// var (
	// 	spiderman      = "Peter Parker"
	// 	ironman        = "Tony Stark"
	// 	captainamerica = "Steve Rogers"
	// )
	// println(spiderman, "is a spiderman", ironman, "is a ironman and",
	// 	captainamerica, "is a captain america")
	var spiderman, ironman, captainamerica string = "Peter Parker", "Tony Stark", "Steve Rogers"
	println("", spiderman, "is a spiderman", ironman, "is a ironman and",
		captainamerica, "is a captain america")
}
